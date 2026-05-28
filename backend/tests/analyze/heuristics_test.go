package analyze_test

import (
	"strings"
	"testing"

	"github.com/anomalyco/resume-reviewer/backend/internal/analyze"
	"github.com/anomalyco/resume-reviewer/backend/internal/pdf"
	"github.com/stretchr/testify/assert"
)

func docFrom(text string) pdf.Document {
	return pdf.Document{
		Pages:    []pdf.Page{{Number: 1, Text: text}},
		FullText: text,
	}
}

func TestCompute_BulletsAndQuantification(t *testing.T) {
	text := `Experience

- Built distributed systems serving 1M users
- Reduced p99 latency by 35%
- Mentored 4 junior engineers
- Improved test coverage
`
	s := analyze.Compute(docFrom(text))
	assert.Equal(t, 4, s.BulletCount)
	// 3 of 4 are quantified (numbers/percent).
	assert.InDelta(t, 0.75, s.QuantifiedBulletRatio, 0.01)
	// All 4 start with strong action verbs.
	assert.InDelta(t, 1.0, s.StrongActionVerbRatio, 0.01)
}

func TestCompute_SectionsAndContact(t *testing.T) {
	text := `Summary
Experienced engineer.

Experience
- Built things

Skills
Go, Postgres

Education
BS CS

Contact: jane.doe@example.com  https://linkedin.com/in/janedoe  +1 (415) 555-1212
`
	s := analyze.Compute(docFrom(text))
	assert.Contains(t, s.DetectedSections, "Summary")
	assert.Contains(t, s.DetectedSections, "Experience")
	assert.Contains(t, s.DetectedSections, "Skills")
	assert.Contains(t, s.DetectedSections, "Education")
	assert.True(t, s.HasEmail)
	assert.True(t, s.HasPhone)
	assert.True(t, s.HasLinkedIn)
	assert.False(t, s.HasStreetAddress)
}

func TestCompute_PIIFlags(t *testing.T) {
	text := `Date of Birth: 1990-01-01
Marital Status: Single
Nationality: American
Photo attached.
123 Main Street`
	s := analyze.Compute(docFrom(text))
	assert.Contains(t, s.PIIFlags, "date_of_birth")
	assert.Contains(t, s.PIIFlags, "marital_status")
	assert.Contains(t, s.PIIFlags, "nationality_or_gender")
	assert.Contains(t, s.PIIFlags, "photo_reference")
	assert.Contains(t, s.PIIFlags, "full_street_address")
}

func TestCompute_NoBullets(t *testing.T) {
	s := analyze.Compute(docFrom("Plain paragraph resume text without bullets."))
	assert.Equal(t, 0, s.BulletCount)
	assert.Equal(t, 0.0, s.QuantifiedBulletRatio)
	assert.Equal(t, 0.0, s.StrongActionVerbRatio)
}

func TestMatchJD_KeywordCoverage(t *testing.T) {
	resume := "Built Go services with Postgres and Kubernetes on AWS."
	jd := "We need a senior engineer with Go, Postgres, Kubernetes, and Terraform experience."
	a := analyze.MatchJD(resume, jd)

	matchedLower := make([]string, 0, len(a.MatchedKeywords))
	for _, k := range a.MatchedKeywords {
		matchedLower = append(matchedLower, strings.ToLower(k))
	}
	assert.Contains(t, matchedLower, "go")
	assert.Contains(t, matchedLower, "postgres")
	assert.Contains(t, matchedLower, "kubernetes")

	missingLower := make([]string, 0, len(a.MissingKeywords))
	for _, k := range a.MissingKeywords {
		missingLower = append(missingLower, strings.ToLower(k))
	}
	assert.Contains(t, missingLower, "terraform")

	assert.Greater(t, a.Coverage, 0.0)
	assert.LessOrEqual(t, a.Coverage, 1.0)
}

func TestMatchJD_EmptyJD(t *testing.T) {
	a := analyze.MatchJD("anything", "  ")
	assert.Empty(t, a.MatchedKeywords)
	assert.Empty(t, a.MissingKeywords)
	assert.Equal(t, 0.0, a.Coverage)
}

func TestDetectMultiColumn_TextFallback(t *testing.T) {
	// Build a document with many lines containing large internal whitespace gaps.
	var b strings.Builder
	for i := 0; i < 40; i++ {
		b.WriteString("Left col text     Right col text    more here   end\n")
	}
	s := analyze.Compute(docFrom(b.String()))
	assert.True(t, s.SuspectedMultiColumn)
}
