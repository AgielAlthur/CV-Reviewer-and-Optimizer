# Manual Deploy and Test Guide

Step-by-step instructions for running the resume-reviewer app locally and exercising it end-to-end from a browser. Targets a single developer machine using the local-AI (Ollama) configuration.

## Table of contents

- [Architecture at a glance](#architecture-at-a-glance)
- [Prerequisites](#prerequisites)
- [Step 0: sanity check](#step-0-sanity-check)
- [Step 1: pre-warm Ollama (optional)](#step-1-pre-warm-ollama-optional)
- [Step 2: start the backend](#step-2-start-the-backend)
- [Step 3: start the frontend](#step-3-start-the-frontend)
- [Step 4: open the app](#step-4-open-the-app)
- [Step 5: happy-path review](#step-5-happy-path-review)
- [Step 6: download the reports](#step-6-download-the-reports)
- [Step 7: try a JD-aligned run](#step-7-try-a-jd-aligned-run)
- [Step 8: optimize the CV](#step-8-optimize-the-cv)
- [Step 9: negative paths](#step-9-negative-paths)
- [Step 10: shutdown](#step-10-shutdown)
- [Common issues](#common-issues)
- [Expected latencies](#expected-latencies)
- [Related docs](#related-docs)

## Architecture at a glance

Three independent processes run on `localhost`:

```
Browser (http://localhost:5173)
   |
   v
Vite dev server (5173)  --proxies /api/*-->  Go backend (8080)
                                                 |
                                                 v
                                       Ollama (11434) -- qwen2.5:7b-instruct
```

The Vite dev server proxies `/api/*` to the Go backend, so the browser does not need to know about port 8080. The backend talks to Ollama over its OpenAI-compatible endpoint.

## Prerequisites

- Go 1.22+
- Node.js 20 LTS recommended (tested on Node 24)
- Ollama installed and running (tray app on Windows)
- Model pulled: `ollama pull qwen2.5:7b-instruct`
- `backend/.env` populated with the local Ollama configuration (see [DEVELOPMENT.md](DEVELOPMENT.md#running-with-a-local-model-ollama))
- Frontend dependencies installed: `cd frontend && npm install`

## Step 0: sanity check

Open any PowerShell and verify each dependency responds:

```powershell
ollama list
curl http://localhost:11434/v1/models
go version
node -v
```

Expected output:

- `qwen2.5:7b-instruct` appears in the model list
- A JSON object listing the model from the `/v1/models` endpoint
- Go 1.23.x or newer
- Node v20+ (tested on v24)

If Ollama does not respond, open the Ollama tray app from the Start menu. If it does not exist there, reinstall and reboot.

## Step 1: pre-warm Ollama (optional)

The first generation after Ollama is idle spends ~30 s loading the model into VRAM. To pay that cost up front:

```powershell
'{"model":"qwen2.5:7b-instruct","prompt":"hi","stream":false}' | Out-File -Encoding ascii -NoNewline $env:TEMP\warm.json
curl http://localhost:11434/api/generate --data-binary "@$env:TEMP\warm.json"
```

When the JSON response prints, the model is hot and stays in VRAM for ~5 minutes of idle.

## Step 2: start the backend

Open a dedicated terminal (call it Terminal A):

```powershell
cd C:\Users\todal\Documents\Kerja\private-projects\resume-reviewer\backend
go run ./cmd/server
```

You should see a JSON log line similar to:

```
{"addr":":8080","level":"info","msg":"starting http server","time":"..."}
```

In a separate quick shell, verify the health endpoint:

```powershell
curl http://localhost:8080/api/v1/health
```

Expected: `{"status":"ok"}`.

Leave Terminal A alone. Pressing Ctrl+C in it later will stop the backend.

## Step 3: start the frontend

Open a second dedicated terminal (Terminal B):

```powershell
cd C:\Users\todal\Documents\Kerja\private-projects\resume-reviewer\frontend
npm run dev
```

Expected output:

```
  VITE v5.4.x  ready in ... ms
  Local:   http://localhost:5173/
```

Leave Terminal B alone too.

## Step 4: open the app

Open `http://localhost:5173` in Chrome, Edge, or Firefox.

You should land on the Upload page with:

- File drop zone and file picker
- Role dropdown (SWE, DevOps-SRE, Data-ML, Security, PM-Tech)
- Level dropdown (Junior, Mid, Senior, Staff)
- Optional Job Description textarea
- Submit button

## Step 5: happy-path review

1. Pick a PDF resume. The easiest option is the bundled sample at `backend\tests\fixtures\sample.pdf`. Any text-based PDF up to 5 MB and 5 pages works.
2. Role = SWE, Level = Mid. Leave the Job Description blank for the first run.
3. Click Submit.
4. A loading state appears. Wait 15-30 s if the model is warm, or 30-90 s if cold.
5. The browser navigates to `/reviews/<id>`. The Results page should show:
   - Overall score (large numeric, 0-100)
   - One-sentence verdict
   - Recharts bar chart with all six categories (Impact, Skills Match, Experience, Clarity, ATS, Structure)
   - Strengths list
   - Weaknesses list
   - Actionable feedback cards: section, issue, suggestion, optional example rewrite
   - Download Markdown and Download PDF buttons

## Step 6: download the reports

- Click Download Markdown. Save the `.md` file and open it in any text editor. It should be a readable report with header, scores, breakdown table, strengths, weaknesses, and actionable items.
- Click Download PDF. Save the `.pdf` file and open it. It should be a 1-2 page styled report with the same content.

## Step 7: try a JD-aligned run

1. Navigate back to `/` (Upload page).
2. Choose the same PDF.
3. Paste a real job posting into the Job Description field.
4. Submit.

The Results page should now additionally include:

- JD alignment notes section near the top of the page
- Higher or lower Skills Match subscore depending on JD overlap

## Step 8: optimize the CV

On the Results page, scroll past the actionable feedback section to find the **Optimize CV** panel.

1. Click **Generate optimized CV**. Wait 15-60 s (same latency profile as a review).
2. The page should scroll to the new `Optimized CV` section and render the rewritten resume as markdown.
3. Verify the rewrite:
   - Same companies, titles, and dates as the original.
   - Bullets start with strong verbs and contain numbers where the source supported it; otherwise bracketed placeholders like `[add metric: e.g. % latency reduction]`.
   - Standard sections (Summary, Experience, Skills, Education, Projects).
   - Length looks appropriate for the selected level.
4. Click **Download Markdown**. Open the `.md` and confirm the content matches the on-screen rendering.
5. Click **Download PDF**. Open the `.pdf` and confirm:
   - Text reads cleanly (no `â€"` mojibake — em dashes are rendered as `--`, smart quotes as `'`/`"`, ellipsis as `...`, bullets as `*`).
   - Layout is single-column.
6. Click **Regenerate** to produce a different rewrite from the same review (each call is a fresh AI invocation).

## Step 9: negative paths

These are optional but useful for confirming the error UI.

| Trigger                                                              | Expected error code        | UI behavior                |
| -------------------------------------------------------------------- | -------------------------- | -------------------------- |
| Upload a non-PDF file (e.g. `.docx`)                                 | `invalid_input`            | Inline error               |
| Upload a PDF larger than 5 MB                                        | `upload_too_big`           | Inline error               |
| Upload a PDF with more than 5 pages                                  | `too_many_pages`           | Inline error               |
| Upload a scanned (image-only) PDF                                    | `scanned_pdf`              | Inline error               |
| Submit 31+ times within an hour from the same IP                     | HTTP 429 (rate limit)      | Toast or inline error      |
| Wait 30+ minutes after a review, then refresh `/reviews/<id>`        | `not_found`                | 404 page or inline error   |

To exercise the page-limit or upload-size paths without finding edge-case PDFs, you can temporarily lower `MAX_PAGES` or `MAX_UPLOAD_MB` in `backend/.env` and restart the backend.

## Step 10: shutdown

- Terminal A: Ctrl+C to stop the backend.
- Terminal B: Ctrl+C to stop Vite.
- Ollama tray app: leave it running (idle cost is low), or right-click the tray icon and quit.

If a terminal becomes unresponsive, kill the process by PID:

```powershell
Get-NetTCPConnection -LocalPort 8080 | Select-Object OwningProcess
Stop-Process -Id <pid> -Force
```

Repeat for port 5173 if needed.

## Common issues

| Symptom                                          | Likely cause                         | Fix                                                                 |
| ------------------------------------------------ | ------------------------------------ | ------------------------------------------------------------------- |
| Browser shows connection refused on `:5173`      | Vite not running                     | Check Terminal B                                                    |
| `Network Error` on submit                        | Backend not running                  | Check Terminal A; probe `/api/v1/health`                            |
| Submit hangs longer than 2 minutes               | Ollama not running or model unloaded | `curl localhost:11434/v1/models`; pre-warm via Step 1               |
| "PDF appears scanned" error on a real CV         | Image-only PDF (e.g. from a scanner) | Re-export from Word, Pages, or Google Docs as a text PDF            |
| "PDF exceeds page limit"                         | More than 5 pages                    | Trim, or raise `MAX_PAGES` in `backend/.env` and restart backend    |
| CORS error in browser console                    | `CORS_ORIGIN` mismatch               | Ensure `CORS_ORIGIN=http://localhost:5173` in `backend/.env`        |
| HTTP 429 Too Many Requests                       | Hit 30/hour rate limit               | Wait, or raise `RATE_LIMIT_PER_HOUR` in `.env`                      |
| Role rejected with `invalid input: role "swe"`   | Wrong casing (only happens via curl) | Use exact casing: `SWE`, `DevOps-SRE`, etc. UI sends correct values |
| Backend exits with `fx start error`              | Missing env var or config mismatch   | Re-check `backend/.env` against `backend/.env.example`              |

## Expected latencies

| Action                      | Typical time          |
| --------------------------- | --------------------- |
| Page load                   | < 1 s                 |
| Health check                | < 10 ms               |
| First review (cold Ollama)  | 30-90 s               |
| Subsequent review (warm)    | 15-30 s               |
| `GET /reviews/{id}`         | < 10 ms (cached)      |
| Markdown report download    | < 50 ms               |
| PDF report download         | < 100 ms              |

Cloud `gpt-4o` latency (when configured without `OPENAI_BASE_URL`) is typically 3-8 s per review. Local-model latency depends heavily on GPU; the numbers above target an RTX 3080-class card.

## Related docs

- [ARCHITECTURE.md](ARCHITECTURE.md)
- [API.md](API.md)
- [AI_RUBRIC.md](AI_RUBRIC.md)
- [DEVELOPMENT.md](DEVELOPMENT.md)
- [PDF_PROCESSING.md](PDF_PROCESSING.md)
- [ROADMAP.md](ROADMAP.md)
