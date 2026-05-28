# Development Guide

How to run, test, and contribute to the resume-reviewer project locally.

## Table of contents

- [Prerequisites](#prerequisites)
- [First-time setup](#first-time-setup)
- [Running locally](#running-locally)
- [Environment variables](#environment-variables)
- [Tests](#tests)
- [Project conventions](#project-conventions)
- [Adding a new module](#adding-a-new-module)
- [Adding a new role or level](#adding-a-new-role-or-level)
- [Troubleshooting](#troubleshooting)

## Prerequisites

- Go 1.22+
- Node.js 20 LTS recommended (works on 20+; tested on Node 24)
- An OpenAI API key with access to `gpt-4o`, **or** any OpenAI-compatible endpoint — common choices:
  - [DeepSeek](https://platform.deepseek.com/) (`deepseek-chat`) — cheap cloud option, see [DeepSeek config](#using-deepseek)
  - [Ollama](https://ollama.com/) with `qwen2.5:7b-instruct` — fully local, see [AI_RUBRIC.md](AI_RUBRIC.md#local-model-alternative-ollama)
- `make` (optional but recommended; Windows users can run the underlying commands manually)

## First-time setup

```bash
# Backend env
cp backend/.env.example backend/.env
# Edit backend/.env and set OPENAI_API_KEY

# Backend deps
cd backend && go mod tidy && cd ..

# Frontend deps
cd frontend && npm install && cd ..
```

## Running locally

In two terminals:

```bash
# Terminal A
make dev-backend       # go run ./cmd/server (port 8080)

# Terminal B
make dev-frontend      # vite dev server (port 5173, proxies /api -> 8080)
```

Open `http://localhost:5173`.

### Running with a local model (Ollama)

To avoid OpenAI billing, point the backend at a local OpenAI-compatible endpoint:

```bash
# One-time
ollama pull qwen2.5:7b-instruct

# In backend/.env
OPENAI_BASE_URL=http://localhost:11434/v1
OPENAI_MODEL=qwen2.5:7b-instruct
OPENAI_API_KEY=ollama
OPENAI_TIMEOUT_SECONDS=120
```

The client auto-detects the local mode when `OPENAI_BASE_URL` is set and downgrades to the `json_object` response format with the schema inlined in the prompt. See [AI_RUBRIC.md](AI_RUBRIC.md#local-model-alternative-ollama) for the tradeoffs.

### Using DeepSeek

DeepSeek exposes an OpenAI-compatible API at `https://api.deepseek.com/v1`. It works without code changes:

```bash
# In backend/.env
OPENAI_API_KEY=sk-...your-deepseek-key...
OPENAI_BASE_URL=https://api.deepseek.com/v1
OPENAI_MODEL=deepseek-chat
OPENAI_TIMEOUT_SECONDS=120
```

Because `OPENAI_BASE_URL` is non-empty, the client uses the same "local-compatible" code path as Ollama (`json_object` response format with inlined schema reminder). DeepSeek's JSON adherence is solid in practice. Latency is typically 10-30 s per review.

## Environment variables

Loaded from `backend/.env` by `godotenv` and parsed by `kelseyhightower/envconfig`.

| Variable                 | Default                    | Purpose                                |
| ------------------------ | -------------------------- | -------------------------------------- |
| `PORT`                   | `8080`                     | HTTP listen port                       |
| `LOG_LEVEL`              | `info`                     | Logrus level                           |
| `CORS_ORIGIN`            | `http://localhost:5173`    | Comma-separated allowed origins        |
| `OPENAI_API_KEY`         | (required)                 | OpenAI API key (any non-empty value for local servers) |
| `OPENAI_BASE_URL`        | (empty)                    | Set to e.g. `http://localhost:11434/v1` for Ollama     |
| `OPENAI_MODEL`           | `gpt-4o`                   | Model name                             |
| `OPENAI_TIMEOUT_SECONDS` | `60`                       | Per-request timeout                    |
| `MAX_UPLOAD_MB`          | `5`                        | Max PDF upload size                    |
| `MAX_PAGES`              | `5`                        | Max PDF page count                     |
| `MIN_EXTRACTED_CHARS`    | `200`                      | Below this -> reject as scanned        |
| `REVIEW_TTL_MINUTES`     | `30`                       | In-memory review retention             |
| `RATE_LIMIT_PER_HOUR`    | `30`                       | Per-IP rate limit for `POST /reviews`  |

## Tests

```bash
make test-backend                       # all backend tests
cd backend && go test ./tests/analyze   # one package
cd backend && go test -run TestCreate_HappyPath ./tests/modules/review/usecase
```

Tests live under `backend/tests/` and mirror production layout (see [AGENTS guidance](../AGENTS.md)):

```
backend/tests/
  ai/rubric_test.go
  analyze/heuristics_test.go
  modules/review/
    mocks/mocks.go
    usecase/usecase_test.go
```

Mocks (`Extractor`, `AIClient`, `NoopRenderer`) are hand-written test doubles in `tests/modules/review/mocks`. They avoid pulling in OpenAI or actual PDF parsing during unit tests.

Frontend tests are not yet wired (placeholder `npm test` in Makefile). When added, prefer Vitest.

## Project conventions

- **Backend layout** follows the global Go skeleton: `internal/modules/<name>/{bootstrap.go, domain, repository, usecase, delivery/rest}`, one usecase per file.
- **Dependency injection** via `uber-go/fx`. Each module exposes a `Module` `fx.Option` from its `bootstrap.go`.
- **Errors**: typed sentinels in `domain`; HTTP mapping in `delivery/rest/handler.go::mapError`.
- **Context propagation**: every public usecase/repository method takes `context.Context` and forwards it.
- **Logging**: Logrus with structured fields (`module`, `func`, `review_id`).
- **Formatting**: `gofmt -w .` and `go vet ./...` before commit.
- **Docs**: GitHub-flavored Markdown, no emojis, ASCII diagrams, relative cross-links, ToC for files longer than ~100 lines.

## Adding a new module

1. Create `backend/internal/modules/<name>/` mirroring `review/`.
2. Define `domain` types and sentinel errors.
3. Define `repository.Repository` interface; provide an in-memory impl if useful.
4. Define `usecase.UseCase` interface and `Impl` with one file per operation.
5. Build `delivery/rest/handler.go` and `routes.go`.
6. Wire providers in `bootstrap.go` (export `var Module = fx.Options(...)`).
7. Include the new module's `Module` from `cmd/server/main.go`.
8. Mirror tests under `backend/tests/modules/<name>/`.

## Adding a new role or level

1. Add the constant to `backend/internal/modules/review/domain/review.go` (`Role` or `Level`).
2. Append to `AllRoles()` / `AllLevels()`.
3. Append to the `ROLES` / `LEVELS` arrays in `frontend/src/types/review.ts`.
4. Optionally tune the system prompt in `backend/internal/ai/prompts.go` to mention the new role's signals.
5. Add a unit test covering validation acceptance.

## Troubleshooting

- **`OPENAI_API_KEY` not set**: server starts but `POST /reviews` returns 500 with `openai client not configured`. Set the key in `backend/.env`.
- **`scanned_pdf` error on a real PDF**: open the source in Word/Pages and re-export as PDF; many "PDFs" exported by scanners are image-only.
- **`too_many_pages`**: tune `MAX_PAGES` in `.env` if needed.
- **CORS errors in browser**: ensure `CORS_ORIGIN` matches your Vite dev URL (default `http://localhost:5173`).
- **Stale gopls errors in editor**: backend builds cleanly with `go build ./...`. Restart gopls if your editor still flags imports.

## Related docs

- [ARCHITECTURE.md](ARCHITECTURE.md)
- [API.md](API.md)
- [AI_RUBRIC.md](AI_RUBRIC.md)
- [PDF_PROCESSING.md](PDF_PROCESSING.md)
- [ROADMAP.md](ROADMAP.md)
