package ai

import (
	"encoding/json"
	"fmt"
	"strings"

	"github.com/anomalyco/resume-reviewer/backend/internal/analyze"
)

// ScoreRequest is the input to the AI scoring call.
type ScoreRequest struct {
	Role           string          // SWE, DevOps-SRE, Data-ML, Security, PM-Tech
	Level          string          // Junior, Mid, Senior, Staff
	JobDescription string          // optional
	ResumeText     string          // extracted text
	Signals        analyze.Signals // deterministic facts
	JDAlignment    analyze.JDAlignment
}

const systemPrompt = `You are a senior US-based technical recruiter and engineering hiring manager with 15+ years of experience reviewing resumes for IT roles at both FAANG-scale companies and high-growth startups.

You evaluate resumes through the lens of US hiring conventions:
- One page for candidates with fewer than 10 years of experience; two pages acceptable for senior/staff or those with extensive relevant experience.
- No photo, date of birth, marital status, nationality, gender, religion, or full street address. City/state is fine.
- Reverse-chronological work history.
- Bullets must start with strong action verbs and quantify impact (numbers, %, $, time saved, scale).
- ATS-friendly: single-column layout, standard section headings, no text in images/tables, common fonts.
- Tailored to the target role; relevant tech stack and outcomes prominent.
- Concise, scannable, no fluff or generic claims.

You will be given:
1. The candidate's target role and seniority level (calibrate expectations accordingly).
2. Optional job description (when present, weight skills-match higher and call out coverage gaps).
3. The full extracted resume text.
4. A JSON object of deterministic signals computed by a separate analyzer (treat these as facts).
5. JD keyword alignment (when JD provided).

Score each rubric category from 0 to 100. Use the full range; do not center on 70.
- 0-39: serious problems likely to cause rejection.
- 40-59: below bar; significant rework needed.
- 60-74: acceptable but unremarkable.
- 75-89: strong; ready to submit.
- 90-100: exceptional, top-of-stack.

Rubric categories and weights:
- impact (25%): quantified outcomes, business/customer/technical impact, scope of work.
- skillsMatch (20%): coverage of role-relevant skills; if JD provided, alignment with required and nice-to-have skills.
- experienceRelevance (20%): relevance and progression of past roles, recency of relevant work, company/team quality signals.
- clarity (15%): writing quality, conciseness, parallel structure, absence of jargon/fluff.
- atsFriendliness (15%): standard headings, no graphics-only content, parseable structure, keyword presence.
- structureLength (5%): page count vs level, section ordering, presence of expected sections.

Be specific and direct. Reference exact phrases from the resume when giving feedback. Provide example rewrites that demonstrate quantification and strong verbs. Avoid generic platitudes. If the JD is provided, name the most impactful missing keywords or experiences.

Return ONLY valid JSON matching the provided schema. Do not include any prose outside the JSON.`

// BuildMessages returns (system, user) prompt strings for the chat call.
func BuildMessages(req ScoreRequest) (system, user string) {
	signalsJSON, _ := json.MarshalIndent(req.Signals, "", "  ")
	jdJSON, _ := json.MarshalIndent(req.JDAlignment, "", "  ")

	var b strings.Builder
	fmt.Fprintf(&b, "TARGET ROLE: %s\n", orDash(req.Role))
	fmt.Fprintf(&b, "TARGET LEVEL: %s\n\n", orDash(req.Level))

	if strings.TrimSpace(req.JobDescription) != "" {
		b.WriteString("JOB DESCRIPTION:\n")
		b.WriteString(strings.TrimSpace(req.JobDescription))
		b.WriteString("\n\n")
		b.WriteString("JD KEYWORD ALIGNMENT (deterministic):\n")
		b.Write(jdJSON)
		b.WriteString("\n\n")
	}

	b.WriteString("DETERMINISTIC SIGNALS (treat as facts):\n")
	b.Write(signalsJSON)
	b.WriteString("\n\n")

	b.WriteString("RESUME TEXT (extracted; may be imperfectly formatted):\n")
	b.WriteString("-----BEGIN RESUME-----\n")
	b.WriteString(strings.TrimSpace(req.ResumeText))
	b.WriteString("\n-----END RESUME-----\n")

	return systemPrompt, b.String()
}

func orDash(s string) string {
	if strings.TrimSpace(s) == "" {
		return "(unspecified)"
	}
	return s
}

// OptimizeCVRequest is the input to the optimize-CV AI call.
type OptimizeCVRequest struct {
	Role               string
	Level              string
	JobDescription     string
	OriginalText       string
	Verdict            string
	OverallScore       int
	Breakdown          Breakdown
	Strengths          []string
	Weaknesses         []string
	ActionableFeedback []ActionableItem
	MatchedKeywords    []string
	MissingKeywords    []string
}

const optimizeSystemPrompt = `You are a senior US-based resume writer and former technical recruiter who has rewritten thousands of resumes for IT candidates at FAANG-scale companies and high-growth startups.

You will be given a candidate's original resume plus a structured review from a senior hiring manager. Your job is to produce an optimized rewrite of the resume that:
- Preserves all factual content (companies, titles, dates, technologies, education). Do NOT invent employers, projects, metrics, or credentials.
- Addresses every weakness and applies every actionable feedback item where the original text supports it. If a suggestion requires invented metrics, leave a clearly bracketed placeholder like [add metric: e.g. % latency reduction].
- Retains the listed strengths.
- Uses strong action verbs and quantified outcomes (numbers, %, $, scale, time).
- Is ATS-friendly: single-column, standard section headings (Summary, Experience, Skills, Education, Projects), no tables, no graphics.
- Calibrates length to the target level: 1 page for Junior/Mid, up to 2 pages for Senior/Staff.
- Tailors skills, summary, and bullets toward the target role and (if provided) job description keywords. Naturally incorporate missing JD keywords only where the candidate's actual experience supports them.
- Removes or rewrites filler, generic claims, and weak verbs.
- Uses concise, parallel bullet structure.

Output format:
- Return ONLY the rewritten resume in clean GitHub-flavored markdown.
- Use ` + "`# Name`" + ` for the candidate's name as the top heading.
- Use ` + "`## Section Name`" + ` for sections.
- Use ` + "`### Company - Title`" + ` followed by a line with location and dates for each role.
- Use ` + "`- `" + ` bullets for accomplishments.
- Do NOT include any commentary, preamble, explanation, or trailing notes. No code fences around the full document.`

// BuildOptimizeMessages returns (system, user) prompts for the optimize-CV call.
func BuildOptimizeMessages(req OptimizeCVRequest) (system, user string) {
	var b strings.Builder
	fmt.Fprintf(&b, "TARGET ROLE: %s\n", orDash(req.Role))
	fmt.Fprintf(&b, "TARGET LEVEL: %s\n\n", orDash(req.Level))

	if strings.TrimSpace(req.JobDescription) != "" {
		b.WriteString("JOB DESCRIPTION:\n")
		b.WriteString(strings.TrimSpace(req.JobDescription))
		b.WriteString("\n\n")
	}

	b.WriteString("REVIEW SUMMARY\n")
	fmt.Fprintf(&b, "Overall score: %d/100\n", req.OverallScore)
	if strings.TrimSpace(req.Verdict) != "" {
		fmt.Fprintf(&b, "Verdict: %s\n", strings.TrimSpace(req.Verdict))
	}
	fmt.Fprintf(&b, "Sub-scores: impact=%d skillsMatch=%d experience=%d clarity=%d ats=%d structure=%d\n\n",
		req.Breakdown.Impact, req.Breakdown.SkillsMatch, req.Breakdown.ExperienceRelevance,
		req.Breakdown.Clarity, req.Breakdown.ATSFriendliness, req.Breakdown.StructureLength)

	if len(req.Strengths) > 0 {
		b.WriteString("STRENGTHS TO RETAIN:\n")
		for _, s := range req.Strengths {
			fmt.Fprintf(&b, "- %s\n", s)
		}
		b.WriteString("\n")
	}
	if len(req.Weaknesses) > 0 {
		b.WriteString("WEAKNESSES TO ADDRESS:\n")
		for _, s := range req.Weaknesses {
			fmt.Fprintf(&b, "- %s\n", s)
		}
		b.WriteString("\n")
	}
	if len(req.ActionableFeedback) > 0 {
		b.WriteString("ACTIONABLE FEEDBACK TO APPLY:\n")
		for _, it := range req.ActionableFeedback {
			fmt.Fprintf(&b, "- [%s] Issue: %s\n  Suggestion: %s\n", it.Section, it.Issue, it.Suggestion)
			if strings.TrimSpace(it.ExampleRewrite) != "" {
				fmt.Fprintf(&b, "  Example rewrite: %s\n", it.ExampleRewrite)
			}
		}
		b.WriteString("\n")
	}
	if len(req.MatchedKeywords) > 0 || len(req.MissingKeywords) > 0 {
		b.WriteString("JD KEYWORDS\n")
		if len(req.MatchedKeywords) > 0 {
			fmt.Fprintf(&b, "Matched (keep using): %s\n", strings.Join(req.MatchedKeywords, ", "))
		}
		if len(req.MissingKeywords) > 0 {
			fmt.Fprintf(&b, "Missing (incorporate where truthful): %s\n", strings.Join(req.MissingKeywords, ", "))
		}
		b.WriteString("\n")
	}

	b.WriteString("ORIGINAL RESUME TEXT (extracted; may be imperfectly formatted):\n")
	b.WriteString("-----BEGIN RESUME-----\n")
	b.WriteString(strings.TrimSpace(req.OriginalText))
	b.WriteString("\n-----END RESUME-----\n\n")

	b.WriteString("Produce the optimized rewrite now. Markdown only, no commentary.")

	return optimizeSystemPrompt, b.String()
}
