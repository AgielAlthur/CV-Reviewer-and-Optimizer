# Architecture

Layered, dependency-injected Go service behind a React SPA. The backend follows the global Go skeleton: delivery -> usecase -> repository -> domain.

## High-level diagram

```
+-------------------+      multipart       +---------------------+
|  React SPA        |  POST /api/v1/...    |  Echo HTTP server   |
|  (Vite, Tailwind) +--------------------->+  (cmd/server)       |
+---------+---------+                      +----------+----------+
          |                                            |
          | JSON                                       v
          |                                  +--------------------+
          |                                  |  Middleware        |
          |                                  |  - RequestID       |
          |                                  |  - CORS            |
          |                                  |  - BodyLimit (5MB) |
          |                                  |  - RateLimit (30/h)|
          |                                  +---------+----------+
          |                                            |
          |                                            v
          |                                  +--------------------+
          |                                  |  Delivery (REST)   |
          |                                  |  review/handler.go |
          |                                  +---------+----------+
          |                                            |
          |                                            v
          |                                  +--------------------+
          |                                  |  Usecase           |
          |                                  |  Create / Get /    |
          |                                  |  ExportReport      |
          |                                  +---+----+----+--+---+
          |                                      |    |    |  |
          |                                      v    v    v  v
          |                            +-------+ +---+ +---+ +-----+
          |                            |Extract| |AI | |Rep| |Repo |
          |                            |  PDF  | |GPT| |ort| |Mem  |
          |                            +-------+ +---+ +---+ +-----+
          |                                ^                   ^
          |                                |                   |
          |                                +-- Heuristics      |
          |                                    (deterministic) |
          |                                                    |
          +<------------ JSON response (Review) ----------------+
```

## Module layout (`internal/modules/review`)

```
review/
  bootstrap.go              -- fx module wiring (providers, lifecycle)
  domain/review.go          -- Role, Level, Review, domain errors
  repository/repository.go  -- Repository iface + MemoryRepository (TTL)
  usecase/
    usecase.go              -- UseCase iface + Impl + constructor
    create_review.go        -- validate -> extract -> heuristics -> AI -> save
    get_by_id.go            -- repo lookup
    export_report.go        -- format routing (md / pdf)
    optimize_cv.go          -- AI-rewrite original resume (markdown out)
  delivery/rest/
    handler.go              -- HTTP handlers, error mapping
    routes.go               -- route registration
```

Tests mirror this layout under `tests/modules/review/`.

## Request flow: `POST /api/v1/reviews`

1. Echo middleware: request id assigned, CORS validated, body limited to 5 MB, per-IP rate limit consulted.
2. Handler reads multipart form fields (`file`, `role`, `level`, `jobDescription`).
3. Usecase `Create`:
   - validates role/level/size,
   - calls `pdf.Extractor.Extract` (pure-Go `ledongthuc/pdf`),
   - enforces page count and minimum extracted character thresholds (rejects scanned PDFs),
   - runs `analyze.Compute` for deterministic signals,
   - optionally computes `analyze.MatchJD` for JD keyword coverage,
   - calls `ai.Client.Score` (OpenAI chat completion with strict JSON-schema response format),
   - assembles a `domain.Review` (overall = rubric-weighted sum from `Breakdown.OverallScore`),
   - persists it in the in-memory repo with TTL.
4. Handler returns the `Review` JSON.

## Dependency injection

`cmd/server/main.go` wires the app with `uber-go/fx`:

- `config.Load` -> `*config.Config`
- `logrus.New` -> `*logrus.Logger`
- `pdf.NewLedongthuc` -> `pdf.Extractor`
- `ai.NewOpenAIClient` -> `ai.Client`
- `repository.NewMemoryRepository` -> `repository.Repository`
- `report.NewMarkdownPDFRenderer` -> `report.Renderer`
- `usecase.New` -> `usecase.UseCase`
- `rest.NewHandler` + `rest.Register`

This keeps boundaries swappable: a Postgres repo, a different AI provider, or a different PDF extractor can be substituted without changing the usecase.

## Storage

`MemoryRepository` stores `domain.Review` keyed by id with `expiresAt = now + REVIEW_TTL_MINUTES`. A janitor goroutine evicts expired entries every minute. Restarts drop all reviews — acceptable for v1 (ephemeral).

The `Repository` interface only depends on `domain.Review`, so a SQL implementation can land in v2 without touching the usecase.

## Determinism vs. AI

We separate facts from judgment:

- `internal/analyze` produces objective signals (bullets, quantification ratio, action verbs, sections, contact info, multi-column detection, PII flags, JD keyword overlap).
- These facts are passed to the LLM as ground truth in the user message, reducing hallucination.
- The LLM contributes ranked qualitative judgment (strengths, weaknesses, rewrites, scores) constrained by a strict JSON schema.

See [AI_RUBRIC.md](AI_RUBRIC.md) for the prompt and rubric details.

## Optimize CV flow: `POST /api/v1/reviews/:id/optimize`

A separate usecase reuses the original review for a one-shot rewrite:

1. Handler looks up the review by id (404 if expired).
2. `usecase.OptimizeCV` builds a chat completion call with `ai.BuildOptimizeMessages(role, level, jd, originalText)` (temperature 0.4, no JSON schema — markdown is the contract).
3. The raw model output is passed through `ai.SanitizeUTF8` (see below) and returned to the client as `{ "text": "..." }`.
4. The frontend stores the markdown locally. Downloads are served two ways:
   - `.md` download is generated client-side from the held string.
   - `.pdf` download POSTs the string back to `POST /api/v1/render/text-pdf`, which calls `report.Renderer.RenderTextPDF` and streams `application/pdf`.

The optimized resume is never persisted server-side; it lives in the browser tab.

## Cross-cutting utilities

- **`ai.SanitizeUTF8`** (`backend/internal/ai/sanitize.go`): algorithmic mojibake repair. Detects sentinel bytes (`0xC3`, `0xC2`, `0xE2`) and reverses double-encoding via `charmap.Windows1252.NewEncoder()`. Fast-path early return when input is clean. Applied to AI output for the optimize flow; the strict-JSON review flow does not need it.
- **`report.pdfSafe`** (`backend/internal/report/pdf_safe.go`): transliterates non-Latin-1 Unicode (em/en dashes, smart quotes, ellipsis, bullets, NBSP, zero-width chars, currency, trademark/copyright) to ASCII before handing strings to gofpdf. Also strips inline markdown emphasis markers (`**`, `__`, backticks). gofpdf's built-in fonts are Latin-1 only; without this pass, raw UTF-8 bytes render as mojibake in PDF readers. See [PDF_PROCESSING.md](PDF_PROCESSING.md#pdf-safe-rendering).

## Cross-cutting

- **Logging**: Logrus structured fields (`module`, `func`, `review_id`).
- **Errors**: typed sentinel errors in `domain` mapped to HTTP status codes in the handler.
- **Context**: every public usecase/repo method takes `context.Context` and propagates it to the OpenAI client.
- **Config**: 12-factor via env vars (`internal/config`). `.env` loaded by `godotenv` in dev only.

## Related docs

- [API.md](API.md)
- [AI_RUBRIC.md](AI_RUBRIC.md)
- [PDF_PROCESSING.md](PDF_PROCESSING.md)
- [DEVELOPMENT.md](DEVELOPMENT.md)
- [ROADMAP.md](ROADMAP.md)
