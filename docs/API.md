# API Reference

Base URL: `http://localhost:8080/api/v1`

All endpoints return JSON unless otherwise noted. Errors use the shape:

```json
{ "error": "human readable message", "code": "short_machine_code" }
```

## Table of contents

- [GET /health](#get-health)
- [POST /reviews](#post-reviews)
- [GET /reviews/:id](#get-reviewsid)
- [GET /reviews/:id/report](#get-reviewsidreport)
- [POST /reviews/:id/optimize](#post-reviewsidoptimize)
- [POST /render/text-pdf](#post-rendertext-pdf)
- [Error codes](#error-codes)
- [Rate limiting](#rate-limiting)

## GET /health

Liveness probe.

**Response 200**

```json
{ "status": "ok" }
```

## POST /reviews

Create a new review. Multipart form upload.

**Form fields**

| Field             | Type   | Required | Notes                                          |
| ----------------- | ------ | -------- | ---------------------------------------------- |
| `file`            | file   | yes      | PDF, max 5 MB, max 5 pages, text-based         |
| `role`            | string | yes      | One of `SWE`, `DevOps-SRE`, `Data-ML`, `Security`, `PM-Tech` |
| `level`           | string | yes      | One of `Junior`, `Mid`, `Senior`, `Staff`      |
| `jobDescription`  | string | no       | Plain text JD, improves JD-fit scoring         |

**Response 200** (truncated example)

```json
{
  "id": "rev_4f9d...",
  "createdAt": "2026-05-20T12:34:56Z",
  "role": "SWE",
  "level": "Senior",
  "overallScore": 78,
  "verdict": "Strong senior SWE candidate with clear impact but light system-design signals.",
  "breakdown": {
    "impact": 80,
    "skillsMatch": 75,
    "experienceRelevance": 70,
    "clarity": 80,
    "atsFriendliness": 90,
    "structureLength": 70
  },
  "strengths": ["..."],
  "weaknesses": ["..."],
  "actionableFeedback": [
    {
      "section": "Experience",
      "issue": "Bullet lacks quantified impact",
      "suggestion": "Lead with a metric and a verb.",
      "exampleRewrite": "Reduced p99 latency by 35% by rewriting the cache layer in Go."
    }
  ],
  "jdAlignment": {
    "matchedKeywords": ["Go", "Postgres"],
    "missingKeywords": ["Terraform"],
    "coverage": 0.67
  },
  "jdAlignmentNotes": "Strong overlap on core stack; missing IaC signals.",
  "deterministicSignals": {
    "pageCount": 2,
    "wordCount": 612,
    "bulletCount": 24,
    "quantifiedBulletRatio": 0.58,
    "strongActionVerbRatio": 0.71,
    "suspectedMultiColumn": false,
    "detectedSections": ["Summary", "Experience", "Skills", "Education"],
    "piiFlags": [],
    "hasEmail": true,
    "hasPhone": true,
    "hasLinkedIn": true,
    "hasStreetAddress": false
  }
}
```

`overallScore` is computed server-side as a weighted sum of `breakdown` (see [AI_RUBRIC.md](AI_RUBRIC.md)).

## GET /reviews/:id

Retrieve a previously created review. Reviews expire after `REVIEW_TTL_MINUTES` (default 30).

**Response 200**: same shape as `POST /reviews`.
**Response 404**: `{"error": "review not found or expired", "code": "not_found"}`

## GET /reviews/:id/report

Render the review as a downloadable report.

**Query parameters**

| Name     | Required | Values         | Default |
| -------- | -------- | -------------- | ------- |
| `format` | no       | `md` \| `pdf`  | `md`    |

**Response**: file download with `Content-Disposition: attachment` header.

- `format=md` -> `text/markdown; charset=utf-8`
- `format=pdf` -> `application/pdf`

## POST /reviews/:id/optimize

Generate an AI-rewritten, ATS-friendly version of the resume previously uploaded under `:id`. Uses the same role, level, and (if supplied) job description from the original review, plus the extracted original resume text.

The endpoint is idempotent in spirit but not cached: each call re-invokes the AI provider.

**Request**: no body.

**Response 200**

```json
{ "text": "# Jane Doe\n\nSenior Software Engineer...\n" }
```

The `text` field is markdown, sanitized through the UTF-8 repair pass (see [ARCHITECTURE.md](ARCHITECTURE.md#cross-cutting-utilities)).

**Response 404**: review id unknown or TTL expired.
**Response 500**: AI provider failure (timeout, network, invalid response).

## POST /render/text-pdf

Render arbitrary markdown-ish text as a downloadable PDF. Intended for the optimized resume returned by `POST /reviews/:id/optimize`, but accepts any content held by the client. Bypasses the review repository.

**Request body**

```json
{ "content": "# Jane Doe\n...", "title": "Optimized Resume" }
```

| Field     | Type   | Required | Notes                                       |
| --------- | ------ | -------- | ------------------------------------------- |
| `content` | string | yes      | Plain text or markdown                      |
| `title`   | string | no       | Defaults to `Optimized Resume`              |

**Response**: `application/pdf` with `Content-Disposition: attachment; filename="optimized-resume.pdf"`.

PDF rendering uses gofpdf with built-in Latin-1 fonts. Non-Latin-1 codepoints (smart quotes, em/en dashes, ellipsis, bullets, etc.) are transliterated to ASCII before rendering. See [PDF_PROCESSING.md](PDF_PROCESSING.md#pdf-safe-rendering).

## Error codes

| HTTP | `code`             | Meaning                                                 |
| ---- | ------------------ | ------------------------------------------------------- |
| 400  | `missing_file`     | `file` form field missing                               |
| 400  | `open_file`        | Could not open uploaded file                            |
| 400  | `read_file`        | Could not read uploaded file                            |
| 400  | `invalid_input`    | Invalid role/level, empty file, or extraction failed    |
| 404  | `not_found`        | Review id unknown or TTL expired                        |
| 413  | `upload_too_big`   | PDF exceeds `MAX_UPLOAD_MB`                             |
| 422  | `scanned_pdf`      | Extracted text below `MIN_EXTRACTED_CHARS`              |
| 422  | `too_many_pages`   | PDF exceeds `MAX_PAGES`                                 |
| 429  | (no body)          | Rate limit exceeded; check `Retry-After` header         |
| 500  | `internal`         | Unhandled server error                                  |

## Rate limiting

`POST /reviews` is limited to `RATE_LIMIT_PER_HOUR` requests per client IP (default 30). When exceeded, the server returns `429 Too Many Requests` with a `Retry-After` header indicating seconds to wait. `GET` endpoints are not rate-limited.

## Related docs

- [ARCHITECTURE.md](ARCHITECTURE.md)
- [AI_RUBRIC.md](AI_RUBRIC.md)
- [PDF_PROCESSING.md](PDF_PROCESSING.md)
