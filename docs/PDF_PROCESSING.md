# PDF Processing

This service extracts plain text from uploaded PDFs without CGO or external binaries. This document explains the constraints, the library chosen, and what we do/do not support.

## Table of contents

- [Goals and constraints](#goals-and-constraints)
- [Library choice](#library-choice)
- [Extraction interface](#extraction-interface)
- [Limits and validation](#limits-and-validation)
- [Scanned PDF rejection](#scanned-pdf-rejection)
- [Multi-column detection](#multi-column-detection)
- [PDF safe rendering](#pdf-safe-rendering)
- [Known limitations](#known-limitations)

## Goals and constraints

- **No CGO**: simplifies cross-compilation and Windows builds.
- **No external binaries**: no `pdftotext`, no `tesseract`, no headless browser.
- **Text-only**: we do not OCR images or extract figures.
- **Bounded**: hard caps on file size, page count, and minimum extracted characters.
- **Deterministic**: the same PDF yields the same text on every run.

## Library choice

We use [`github.com/ledongthuc/pdf`](https://github.com/ledongthuc/pdf), a pure-Go PDF reader. Compared to alternatives:

| Library                | CGO | Per-token coords | Notes                              |
| ---------------------- | --- | ---------------- | ---------------------------------- |
| `ledongthuc/pdf`       | no  | yes (`GetTextByRow`) | Chosen. Pure Go, exposes per-word X/Y. |
| `unidoc/unipdf`        | no  | yes              | License is commercial-restricted.  |
| `dslipak/pdf`          | no  | limited          | Fork; less maintained.             |
| `pdftotext` (poppler)  | n/a | yes              | External binary; violates constraint. |

The per-token X coordinate is what makes multi-column detection feasible without OCR.

## Extraction interface

`backend/internal/pdf/extractor.go`:

```go
type Word struct {
    Text      string
    X, Y      float64
    HasCoords bool
}

type Page struct {
    Number int
    Text   string
    Words  []Word
}

type Document struct {
    Pages    []Page
    FullText string
}

type Extractor interface {
    Extract(ctx context.Context, data []byte) (Document, error)
}
```

The concrete implementation lives in `backend/internal/pdf/ledongthuc.go`. The usecase depends only on the interface, so we can swap the library later (or substitute a mock in tests).

## Limits and validation

Enforced in `usecase.Create` and configurable via env:

| Setting              | Env var               | Default | Failure mode                  |
| -------------------- | --------------------- | ------- | ----------------------------- |
| Max upload size      | `MAX_UPLOAD_MB`       | 5 MB    | 413 `upload_too_big`          |
| Max page count       | `MAX_PAGES`           | 5       | 422 `too_many_pages`          |
| Min extracted chars  | `MIN_EXTRACTED_CHARS` | 200     | 422 `scanned_pdf`             |

Echo also enforces a body limit middleware at the HTTP layer so oversized uploads are rejected before being buffered.

## Scanned PDF rejection

We do not OCR. PDFs whose extracted text is below `MIN_EXTRACTED_CHARS` are rejected with `422 scanned_pdf` and a clear error message telling the user to export the source document as a text PDF.

This is the right tradeoff because:

- OCR adds significant binary/CGO dependencies and latency.
- Users uploading scanned PDFs for ATS purposes will have ATS failures regardless; flagging early is the correct guidance.

## Multi-column detection

Two-stage heuristic in `internal/analyze/heuristics.go::detectMultiColumn`:

1. **Coordinate clustering** (preferred): for each page with >=20 tokens that have coordinates, sort word X positions, compute the midpoint of the range, and count tokens that fall clearly left vs right of the midpoint. If both halves carry >=30% of tokens, the page is likely multi-column.
2. **Text fallback**: if coordinates are unavailable (older PDFs), count lines with large internal whitespace gaps. If >40% of substantive lines have such gaps across 30+ lines, flag as multi-column.

This signal is fed to the AI and surfaced to the user because multi-column resumes often parse poorly in ATS systems.

## PDF safe rendering

The service produces PDFs in two places: the review report (`GET /reviews/:id/report?format=pdf`) and the optimized-CV download (`POST /render/text-pdf`). Both go through [`github.com/jung-kurt/gofpdf`](https://github.com/jung-kurt/gofpdf), a pure-Go PDF writer.

### Why a sanitization pass is needed

gofpdf's bundled core fonts (Helvetica, Times, Courier) are Latin-1 (cp1252) only. When you hand a raw UTF-8 string containing, say, an em dash (U+2014, bytes `0xE2 0x80 0x94`), gofpdf does **not** transcode — it writes the bytes verbatim into the PDF content stream under a Latin-1 font. PDF readers then display three garbage glyphs (`â€"`).

This is invisible at the API layer (the AI returns valid UTF-8, the browser renders it correctly, the markdown download is fine) and only manifests in the PDF.

### The pdfSafe transliteration

`backend/internal/report/pdf_safe.go` defines `pdfSafe(s string) string`, a deterministic mapping from common non-Latin-1 codepoints to ASCII equivalents:

| Codepoint(s)                | Replacement | Reason                       |
| --------------------------- | ----------- | ---------------------------- |
| U+2013 en dash              | `-`         |                              |
| U+2014 em dash              | `--`        |                              |
| U+2018 / U+2019 smart quotes| `'`         |                              |
| U+201C / U+201D smart quotes| `"`         |                              |
| U+2026 ellipsis             | `...`       |                              |
| U+2022, U+25E6, U+00B7      | `*`         | bullets                      |
| U+00A0 NBSP                 | space       |                              |
| U+200B/C/D, U+FEFF          | (removed)   | zero-width / BOM             |
| U+2122 / U+00AE / U+00A9    | `(TM)` / `(R)` / `(C)` |                   |
| U+20AC / U+00A3 / U+00A5    | `EUR` / `GBP` / `JPY`  |                   |

The helper also strips inline markdown emphasis markers (`**`, `__`, single backticks) so the rendered PDF reads cleanly without them. It is applied to **every** text fragment passed to gofpdf in `pdf.go` and `pdf_text.go`.

A guarded test (`pdf_safe_test.go::TestRenderTextPDFNoMojibake`) renders a representative string and asserts the raw UTF-8 em-dash byte sequence does not appear in the PDF output.

### Upstream UTF-8 repair

Separately, `ai.SanitizeUTF8` (`backend/internal/ai/sanitize.go`) repairs **double-encoded** model output (cp1252-over-UTF-8) before it reaches the renderer. See [ARCHITECTURE.md](ARCHITECTURE.md#cross-cutting-utilities).

### Why not embed a Unicode TTF?

A future improvement is to embed a Unicode TrueType font (e.g. DejaVu Sans) so codepoints render natively. That removes the need for `pdfSafe`'s translation table but adds ~500 KB to the binary and requires UTF-8 mode setup at the gofpdf level. Tracked in [ROADMAP.md](ROADMAP.md#v1x-incremental-improvements).

## Known limitations

- Text order may diverge from visual order in heavily styled PDFs; this is a property of the format.
- Tables are flattened to whitespace-separated text.
- Embedded images, charts, and SVG content are ignored.
- Form fields are not extracted.
- Encrypted PDFs are rejected via `invalid_input` from the extractor.

## Related docs

- [ARCHITECTURE.md](ARCHITECTURE.md)
- [API.md](API.md)
- [DEVELOPMENT.md](DEVELOPMENT.md)
