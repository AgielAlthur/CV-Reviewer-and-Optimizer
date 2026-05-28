# Resume Reviewer

AI-powered PDF resume reviewer that scores CVs through the lens of a senior US-based IT hiring manager / tech recruiter.

Upload a PDF, pick the target role and seniority level, optionally paste a job description, and receive an overall score (0-100), a category breakdown, strengths and weaknesses, actionable rewrite suggestions, and an optional Markdown / PDF report.

## Features (v1)

- PDF upload (5 MB / 5 pages max), text-only extraction (no CGO, no external binaries)
- Overall score plus per-category breakdown (Impact, Skills/JD Match, Experience, Clarity, ATS, Structure)
- Actionable feedback grouped by resume section, with example rewrites
- Optional job description matching (keyword coverage)
- Role targeting: SWE, DevOps/SRE, Data/ML, Security, PM-Tech
- Level calibration: Junior / Mid / Senior / Staff
- Deterministic heuristics surfaced alongside AI judgment (transparency)
- Markdown and PDF report export
- **Generate Optimized CV**: one-click AI rewrite that addresses every weakness and feedback item from the review, returned as clean markdown with .md and .pdf downloads
- **UTF-8 mojibake repair** for local-model output (algorithmic reversal of double-encoded text)
- **PDF-safe rendering**: Unicode punctuation transliterated to ASCII for gofpdf's Latin-1 built-in fonts
- In-memory storage with 30 minute TTL (ephemeral, no auth)
- Rate limited to 30 reviews / hour / IP

## Tech Stack

| Layer    | Choice                                                            |
| -------- | ----------------------------------------------------------------- |
| Frontend | React 18 + Vite + TypeScript + Tailwind CSS + recharts            |
| Backend  | Go 1.22 + Echo v4 + uber-go/fx (DI) + Logrus + Testify            |
| AI       | Any OpenAI-compatible endpoint: OpenAI cloud (`gpt-4o`), DeepSeek (`deepseek-chat`), or local Ollama (`qwen2.5:7b-instruct` is the reference local model) |
| PDF      | `github.com/ledongthuc/pdf` (pure Go, no CGO)                     |
| Report   | `github.com/jung-kurt/gofpdf` (pure Go) + Markdown templates      |
| Storage  | In-memory map with TTL (Postgres-ready interface)                 |

## Prerequisites

- Go 1.22+
- Node.js 20 LTS recommended (works on 20+; tested on Node 24)
- One of:
  - An OpenAI API key with access to `gpt-4o`, or
  - A local OpenAI-compatible server such as [Ollama](https://ollama.com/) with `qwen2.5:7b-instruct` pulled (see [docs/AI_RUBRIC.md](docs/AI_RUBRIC.md#local-model-alternative-ollama))
- `make` (optional; on Windows run the raw `go` / `npm` commands shown in the Quickstart)

## Quickstart

```bash
# 1. Configure backend
cp backend/.env.example backend/.env
# edit backend/.env: set OPENAI_API_KEY (cloud) OR uncomment the Ollama block

# 2. Install dependencies
cd backend && go mod tidy && cd ..
cd frontend && npm install && cd ..

# 3. Run both (in two terminals)
# Terminal A - backend
cd backend && go run ./cmd/server
# Terminal B - frontend
cd frontend && npm run dev

# 4. Open http://localhost:5173
```

On macOS/Linux with `make` installed, you can substitute `make dev-backend` and `make dev-frontend` for the raw commands in step 3.

For a full walkthrough including browser-based manual testing, see [docs/MANUAL_TESTING.md](docs/MANUAL_TESTING.md).

## Repository Layout

```
resume-reviewer/
├── backend/                       # Go API (Echo + fx)
│   ├── cmd/server/                # entrypoint
│   ├── internal/
│   │   ├── config/                # env loading
│   │   ├── modules/review/        # delivery / usecase / repository / domain
│   │   ├── pdf/                   # text extractor interface + impl
│   │   ├── analyze/               # deterministic heuristics
│   │   ├── ai/                    # OpenAI client, prompts, schema, rubric
│   │   ├── report/                # Markdown + PDF renderers
│   │   └── middleware/            # CORS, request id, rate limit
│   └── tests/                     # mirrors prod structure
├── frontend/                      # React + Vite + Tailwind
└── docs/                          # architecture, API, rubric, etc.
```

## Documentation

- [docs/ARCHITECTURE.md](docs/ARCHITECTURE.md) - layered architecture, request flow, decisions
- [docs/API.md](docs/API.md) - REST endpoint reference
- [docs/AI_RUBRIC.md](docs/AI_RUBRIC.md) - reviewer persona, scoring rubric, prompt design
- [docs/PDF_PROCESSING.md](docs/PDF_PROCESSING.md) - text-only / no-CGO rationale and limits
- [docs/DEVELOPMENT.md](docs/DEVELOPMENT.md) - local setup, testing, conventions
- [docs/MANUAL_TESTING.md](docs/MANUAL_TESTING.md) - step-by-step manual deploy & browser test guide
- [docs/ROADMAP.md](docs/ROADMAP.md) - v2 backlog

## License

Not yet specified.
