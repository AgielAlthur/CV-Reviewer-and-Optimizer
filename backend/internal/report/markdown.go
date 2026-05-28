package report

import (
	"bytes"
	"fmt"
	"strings"

	"github.com/anomalyco/resume-reviewer/backend/internal/modules/review/domain"
)

// DefaultRenderer is the v1 markdown + gofpdf renderer.
type DefaultRenderer struct{}

// NewDefaultRenderer constructs a new renderer.
func NewDefaultRenderer() *DefaultRenderer { return &DefaultRenderer{} }

// RenderMarkdown renders a review to GitHub-flavored markdown.
func (DefaultRenderer) RenderMarkdown(r domain.Review) ([]byte, error) {
	var b bytes.Buffer

	fmt.Fprintf(&b, "# Resume Review %s\n\n", r.ID)
	fmt.Fprintf(&b, "- Created: %s\n", r.CreatedAt.Format("2006-01-02 15:04 MST"))
	fmt.Fprintf(&b, "- Role: %s\n- Level: %s\n\n", r.Role, r.Level)

	fmt.Fprintf(&b, "## Overall Score: %d / 100\n\n", r.OverallScore)
	if r.Verdict != "" {
		fmt.Fprintf(&b, "> %s\n\n", r.Verdict)
	}

	b.WriteString("## Breakdown\n\n")
	b.WriteString("| Category | Score |\n|---|---|\n")
	fmt.Fprintf(&b, "| Impact & Quantified Achievements | %d |\n", r.Breakdown.Impact)
	fmt.Fprintf(&b, "| Skills / JD Match | %d |\n", r.Breakdown.SkillsMatch)
	fmt.Fprintf(&b, "| Experience Relevance & Progression | %d |\n", r.Breakdown.ExperienceRelevance)
	fmt.Fprintf(&b, "| Clarity & Writing | %d |\n", r.Breakdown.Clarity)
	fmt.Fprintf(&b, "| ATS Friendliness | %d |\n", r.Breakdown.ATSFriendliness)
	fmt.Fprintf(&b, "| Structure & Length | %d |\n\n", r.Breakdown.StructureLength)

	if len(r.Strengths) > 0 {
		b.WriteString("## Strengths\n\n")
		for _, s := range r.Strengths {
			fmt.Fprintf(&b, "- %s\n", s)
		}
		b.WriteString("\n")
	}
	if len(r.Weaknesses) > 0 {
		b.WriteString("## Weaknesses\n\n")
		for _, s := range r.Weaknesses {
			fmt.Fprintf(&b, "- %s\n", s)
		}
		b.WriteString("\n")
	}

	if len(r.ActionableFeedback) > 0 {
		b.WriteString("## Actionable Feedback\n\n")
		for _, it := range r.ActionableFeedback {
			fmt.Fprintf(&b, "### %s\n\n", it.Section)
			fmt.Fprintf(&b, "**Issue:** %s\n\n", it.Issue)
			fmt.Fprintf(&b, "**Suggestion:** %s\n\n", it.Suggestion)
			if strings.TrimSpace(it.ExampleRewrite) != "" {
				fmt.Fprintf(&b, "**Example rewrite:**\n\n> %s\n\n", it.ExampleRewrite)
			}
		}
	}

	if r.JDAlignment != nil {
		b.WriteString("## Job Description Alignment\n\n")
		fmt.Fprintf(&b, "- Coverage: %.0f%%\n", r.JDAlignment.Coverage*100)
		if len(r.JDAlignment.MatchedKeywords) > 0 {
			fmt.Fprintf(&b, "- Matched: %s\n", strings.Join(r.JDAlignment.MatchedKeywords, ", "))
		}
		if len(r.JDAlignment.MissingKeywords) > 0 {
			fmt.Fprintf(&b, "- Missing: %s\n", strings.Join(r.JDAlignment.MissingKeywords, ", "))
		}
		if r.JDAlignmentNotes != "" {
			fmt.Fprintf(&b, "\n%s\n", r.JDAlignmentNotes)
		}
		b.WriteString("\n")
	}

	b.WriteString("## Deterministic Signals\n\n")
	s := r.DeterministicSignals
	fmt.Fprintf(&b, "- Pages: %d\n- Words: %d\n- Bullets: %d\n", s.PageCount, s.WordCount, s.BulletCount)
	fmt.Fprintf(&b, "- Quantified bullets: %.0f%%\n", s.QuantifiedBulletRatio*100)
	fmt.Fprintf(&b, "- Strong action verbs: %.0f%%\n", s.StrongActionVerbRatio*100)
	fmt.Fprintf(&b, "- Suspected multi-column: %v\n", s.SuspectedMultiColumn)
	if len(s.DetectedSections) > 0 {
		fmt.Fprintf(&b, "- Detected sections: %s\n", strings.Join(s.DetectedSections, ", "))
	}
	if len(s.PIIFlags) > 0 {
		fmt.Fprintf(&b, "- PII flags: %s\n", strings.Join(s.PIIFlags, ", "))
	}

	return b.Bytes(), nil
}
