# AI Rubric and Prompt Design

This document describes how the AI scores resumes, the rubric weights, the persona, and how we constrain the model output.

## Table of contents

- [Reviewer persona](#reviewer-persona)
- [Rubric and weights](#rubric-and-weights)
- [Score interpretation](#score-interpretation)
- [Prompt structure](#prompt-structure)
- [Structured output (JSON schema)](#structured-output-json-schema)
- [Optimize CV prompt](#optimize-cv-prompt)
- [Local model alternative (Ollama)](#local-model-alternative-ollama)
- [Deterministic signals fed to the model](#deterministic-signals-fed-to-the-model)
- [Temperature and determinism](#temperature-and-determinism)
- [Known limitations](#known-limitations)

## Reviewer persona

The system prompt frames the model as a *senior US-based technical recruiter and engineering hiring manager with 15+ years of experience reviewing resumes for IT roles at both FAANG-scale companies and high-growth startups.*

Conventions enforced (US-centric):

- One page for <10 YoE; two pages acceptable for Senior/Staff.
- No photo, DOB, marital status, nationality, gender, religion, or full street address; city/state is fine.
- Reverse-chronological work history.
- Bullets start with strong action verbs and quantify impact.
- ATS-friendly single-column layouts with standard section headings.
- Tailored to the target role and JD.

The full system prompt is defined in `backend/internal/ai/prompts.go`.

## Rubric and weights

Defined in `backend/internal/ai/rubric.go`.

| Category               | Weight | What it measures                                                       |
| ---------------------- | -----: | ---------------------------------------------------------------------- |
| `impact`               |   25%  | Quantified outcomes, business/customer/technical impact, scope         |
| `skillsMatch`          |   20%  | Role-relevant skill coverage; JD alignment when provided               |
| `experienceRelevance`  |   20%  | Relevance, progression, recency, company/team quality signals          |
| `clarity`              |   15%  | Writing quality, conciseness, parallelism, lack of fluff               |
| `atsFriendliness`      |   15%  | Standard headings, parseable structure, keyword presence               |
| `structureLength`      |    5%  | Page count vs level, section ordering, expected sections present       |

Each subscore is 0-100. `overallScore` is computed server-side:

```
overall = round( 0.25*impact + 0.20*skillsMatch + 0.20*experienceRelevance
               + 0.15*clarity + 0.15*atsFriendliness + 0.05*structureLength )
```

We compute the overall score from the breakdown rather than trusting a separately produced number — this guarantees internal consistency between the displayed total and the bars users see.

## Score interpretation

| Range  | Verdict band                                       |
| ------ | -------------------------------------------------- |
| 90-100 | Exceptional, top-of-stack                          |
| 75-89  | Strong; ready to submit                            |
| 60-74  | Acceptable but unremarkable                        |
| 40-59  | Below bar; significant rework needed               |
|  0-39  | Serious problems likely to cause rejection         |

The prompt instructs the model to use the full range and avoid centering on 70.

## Prompt structure

`BuildMessages` (in `prompts.go`) constructs two messages:

1. **System**: persona + conventions + rubric + scoring guidance + JSON-only instruction.
2. **User**: structured payload with these labeled sections, in order:
   - `TARGET ROLE`
   - `TARGET LEVEL`
   - `JOB DESCRIPTION` (only when provided)
   - `JD KEYWORD ALIGNMENT` (deterministic JSON, only when JD provided)
   - `DETERMINISTIC SIGNALS` (JSON, always)
   - `RESUME TEXT` (delimited by `-----BEGIN RESUME-----` / `-----END RESUME-----`)

Putting deterministic signals before the resume text reduces hallucinated factual claims about the resume (e.g. fabricating bullet counts or section presence).

## Structured output (JSON schema)

We use OpenAI's [structured outputs](https://platform.openai.com/docs/guides/structured-outputs) with `response_format = json_schema` and `strict: true`. The schema lives in `backend/internal/ai/schema.go` and enforces:

- `verdict`: string, 1-400 chars
- `breakdown`: all six integer subscores, each 0-100, `additionalProperties: false`
- `strengths`, `weaknesses`: arrays of strings, max 8 each
- `actionableFeedback`: array of `{section, issue, suggestion, exampleRewrite?}`, max 15
- `jdAlignmentNotes`: optional string
- Top-level `additionalProperties: false`

This eliminates JSON-parse failure modes and guarantees the response is renderable by the frontend.

## Optimize CV prompt

A second prompt drives `POST /reviews/:id/optimize`. Unlike scoring, the output contract is **markdown, not JSON** — there is no schema and no `response_format`.

The system prompt frames the model as a *senior US-based resume writer and former technical recruiter*. Key constraints:

- Preserve all factual content (companies, titles, dates, technologies, education). Do not invent employers, projects, metrics, or credentials.
- Address every weakness and apply every actionable feedback item where the original text supports it. If a suggestion requires invented metrics, leave a bracketed placeholder like `[add metric: e.g. % latency reduction]`.
- Retain the listed strengths.
- ATS-friendly single-column markdown: `# Name`, `## Section`, `### Company - Title`, `-` bullets.
- Length calibrated to level (1 page Junior/Mid, up to 2 pages Senior/Staff).
- Output markdown only — no preamble, no commentary, no surrounding code fences.

The user message (`BuildOptimizeMessages` in `prompts.go`) is assembled from the saved review:

- `TARGET ROLE`, `TARGET LEVEL`
- `JOB DESCRIPTION` (when provided)
- `REVIEW SUMMARY` (overall score, verdict, sub-scores)
- `STRENGTHS TO RETAIN`
- `WEAKNESSES TO ADDRESS`
- `ACTIONABLE FEEDBACK TO APPLY` (each item's section/issue/suggestion/example)
- `JD KEYWORDS` (matched + missing)
- `ORIGINAL RESUME TEXT` (delimited by `-----BEGIN RESUME-----` / `-----END RESUME-----`)

**Temperature** is raised to `0.4` (vs `0.2` for scoring) to allow phrasing variety in rewrites.

**Sanitization.** Model output is passed through `ai.SanitizeUTF8` (see [ARCHITECTURE.md](ARCHITECTURE.md#cross-cutting-utilities)) before being returned, repairing any double-encoded UTF-8 sequences that local models occasionally emit.

## Local model alternative (Ollama)

The client supports any OpenAI-compatible endpoint via `OPENAI_BASE_URL`. The reference local target is [Ollama](https://ollama.com/) (`/v1` endpoint at `http://localhost:11434/v1`).

**Behavior switch.** When `OPENAI_BASE_URL` is non-empty the client treats the endpoint as local-compatible and changes two things:

1. `response_format` is downgraded from strict `json_schema` to `json_object`. Local servers (Ollama in particular) do not honor OpenAI's strict-schema enforcement; sending `json_schema` either errors or silently falls back.
2. The full JSON schema (`ResponseJSONSchema()` serialized) is inlined into the user message as a reminder block prefixed with `"IMPORTANT: Respond with a single JSON object only..."`. The schema is what the cloud path would have enforced.

When `OPENAI_BASE_URL` is empty the strict cloud path is used unchanged.

**Recommended local model.** `qwen2.5:7b-instruct` — good JSON adherence, ~5 GB on disk, fits comfortably in 10 GB VRAM. Pull once: `ollama pull qwen2.5:7b-instruct`.

**Env vars.**

```
OPENAI_API_KEY=ollama
OPENAI_BASE_URL=http://localhost:11434/v1
OPENAI_MODEL=qwen2.5:7b-instruct
OPENAI_TIMEOUT_SECONDS=120
```

`OPENAI_API_KEY` can be any non-empty value for Ollama; the SDK requires a non-empty key but the local server does not validate it.

**Quality caveats.**

- Smaller open models occasionally emit JSON wrapped in prose or markdown fences despite the `json_object` instruction. The inlined schema reminder mitigates but does not eliminate this. A validation + retry loop is on the [v1.x roadmap](ROADMAP.md).
- Subscore calibration is rougher than `gpt-4o`. Expect verdicts to cluster more, and `actionableFeedback` to be shorter.
- Latency on a single consumer GPU (RTX 3080-class) is typically 20-60 s per review vs ~3-8 s for cloud `gpt-4o`. Raise `OPENAI_TIMEOUT_SECONDS` accordingly.

## Deterministic signals fed to the model

Computed in `backend/internal/analyze/heuristics.go` and presented as facts:

- Page count, word count, bullet count
- Quantified bullet ratio (bullets containing numbers, `%`, or money)
- Strong action verb ratio (curated US-tech verb list)
- Detected sections (Summary, Experience, Skills, Education, Projects, Certifications, Publications, Awards)
- Contact signals (email, phone, LinkedIn)
- PII flags (DOB, marital status, nationality/gender, photo mention, full street address)
- Suspected multi-column layout (x-coordinate clustering, with text-pattern fallback)
- JD alignment (matched/missing keywords, coverage ratio)

Why these matter:

- They give the LLM ground truth for things it tends to misjudge from raw text (bullet quantification, section presence, ATS layout risks).
- They are surfaced to the user in the UI for transparency.

## Temperature and determinism

- `temperature = 0.2` for stability across runs.
- Schema is strict, so output shape is deterministic.
- `top_p` is unset (SDK default).
- We do not currently set `seed`; v2 may add it for reproducibility.

## Known limitations

- The model can still misjudge impact phrasing when bullets are very long; we mitigate by surfacing `quantifiedBulletRatio` as a fact.
- JD keyword matching is purely lexical (no embeddings yet); see [ROADMAP.md](ROADMAP.md).
- Role calibration is conveyed via the prompt; we do not fine-tune per role in v1.
- Verdict text is bounded to 400 chars to keep UI/report compact.

## Related docs

- [ARCHITECTURE.md](ARCHITECTURE.md)
- [API.md](API.md)
- [PDF_PROCESSING.md](PDF_PROCESSING.md)
- [ROADMAP.md](ROADMAP.md)
