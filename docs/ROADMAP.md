# Roadmap

Backlog of capabilities deliberately deferred from v1 so we could ship an ephemeral, single-user-friendly tool quickly. Items are roughly ordered by impact / cost.

## Shipped

- **Optimize CV**: one-click AI rewrite of the uploaded resume that applies the review's actionable feedback. Markdown and PDF downloads. See [API.md](API.md#post-reviewsidoptimize) and [AI_RUBRIC.md](AI_RUBRIC.md#optimize-cv-prompt).
- **UTF-8 mojibake repair**: algorithmic reversal of double-encoded model output (cp1252-over-UTF-8) via `ai.SanitizeUTF8`.
- **PDF-safe text rendering**: transliteration pass (`report.pdfSafe`) that converts non-Latin-1 codepoints to ASCII before gofpdf rendering, eliminating `â€"`-style mojibake in downloaded PDFs.
- **DeepSeek support**: documented configuration for the DeepSeek cloud endpoint via the existing OpenAI-compatible client path. See [DEVELOPMENT.md](DEVELOPMENT.md#using-deepseek).

## v1.x: incremental improvements

- **TrueType Unicode font for PDFs**: replace gofpdf built-in Latin-1 Helvetica with an embedded TTF (e.g. DejaVu Sans) so em dashes, smart quotes, and non-Latin scripts render natively instead of being ASCII-transliterated. Removes the need for `report.pdfSafe`'s codepoint table.
- **PDF text quality**: better whitespace handling between columns, ligature normalization.
- **Verbose-mode prompt**: optional `verbose=true` query param to ask the AI for longer rewrites with before/after pairs.
- **Per-role keyword libraries**: ship curated skill lists for SWE/DevOps/Data/Security/PM-Tech and use them to enrich the deterministic JD alignment.
- **PDF report polish**: header/footer, branded styling, embedded score chart as PNG.
- **Frontend tests**: Vitest + React Testing Library for `UploadPage` and `ResultsPage`.
- **OpenTelemetry tracing**: spans around extract, score, and save in the usecase layer (per global Go convention).
- **Local-AI robustness**: JSON-schema validation + retry loop for non-strict providers (Ollama and similar). When the model emits invalid JSON or fails the schema, re-prompt with the validation errors and a fix-only instruction. Cap at 2 retries.

## v2: persistence and accounts

- **Postgres repository** behind the existing `repository.Repository` interface. Schema: `reviews(id, created_at, role, level, overall_score, payload JSONB)`.
- **User accounts**: sign-in (OAuth: Google, GitHub), per-user review history page.
- **Sharable review links**: short, signed URLs that survive past TTL.
- **Soft-delete + retention controls**.
- **Migration tooling**: `goose` or `golang-migrate`.

## v2: AI improvements

- **Semantic JD matching**: embedding-based skill/keyword alignment in addition to lexical.
- **Multi-pass review**: a second LLM call critiques the first for hallucinations against the resume text.
- **Per-role rubric tuning**: weight overrides per role (e.g. ATS friendliness matters more for PM-Tech apps via large enterprises).
- **Model abstraction**: support Anthropic, local Llama via Ollama, choose at config time.
- **`seed` + cached deterministic re-runs** for "what changed?" diffs across resume revisions.

## v2: UX

- **Side-by-side diff**: paste a revised resume, see how scores moved per category.
- **Section-level highlighting**: click an actionable item to scroll to the relevant bullet (requires PDF.js viewer).
- **Inline JD ingest from URL**: paste an indeed/LinkedIn URL, server fetches & cleans.
- **Cover-letter add-on**: generate a tailored cover letter from the resume + JD using the same persona.

## v2: ops

- **Container image** (`distroless/static`, multi-arch).
- **Postgres + Docker Compose** for local dev parity with v2.
- **Structured request/response logging middleware**.
- **Per-user rate limiting** (today is per-IP).
- **Healthcheck improvements**: include OpenAI reachability status.

## Out of scope

- OCR for scanned PDFs (use a real PDF instead).
- DOCX upload (recruiters/ATS strongly prefer PDF; export it).
- Multi-tenant org accounts.
- Resume *generation* from a profile (this tool is for reviewing, not authoring).

## Related docs

- [ARCHITECTURE.md](ARCHITECTURE.md)
- [AI_RUBRIC.md](AI_RUBRIC.md)
- [DEVELOPMENT.md](DEVELOPMENT.md)
