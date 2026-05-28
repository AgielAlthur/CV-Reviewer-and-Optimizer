package report

import (
	"testing"
	"time"

	"github.com/anomalyco/resume-reviewer/backend/internal/ai"
	"github.com/anomalyco/resume-reviewer/backend/internal/analyze"
	"github.com/anomalyco/resume-reviewer/backend/internal/modules/review/domain"
)

func TestRenderPDF_SmokeTest(t *testing.T) {
	rev := domain.Review{
		ID:           "test-id-1234",
		CreatedAt:    time.Now(),
		Role:         "SWE",
		Level:        "Mid",
		OverallScore: 75,
		Verdict:      "A solid mid-level resume with quantified achievements but lacking depth in system design.",
		Breakdown: ai.Breakdown{
			Impact: 80, SkillsMatch: 70, ExperienceRelevance: 75,
			Clarity: 80, ATSFriendliness: 70, StructureLength: 65,
		},
		Strengths:  []string{"Strong quantified bullets", "Clear progression"},
		Weaknesses: []string{"Missing system design experience", "Lacks leadership signals"},
		ActionableFeedback: []ai.ActionableItem{
			{Section: "Experience", Issue: "Bullets lack metrics", Suggestion: "Add numbers", ExampleRewrite: "Reduced API latency by 35% (p99)"},
		},
		DeterministicSignals: analyze.Signals{
			PageCount: 1, WordCount: 450, BulletCount: 18,
			QuantifiedBulletRatio: 0.6, StrongActionVerbRatio: 0.7,
			DetectedSections: []string{"Experience", "Education", "Skills"},
		},
	}
	r := NewDefaultRenderer()
	data, err := r.RenderPDF(rev)
	if err != nil {
		t.Fatalf("RenderPDF returned error: %v", err)
	}
	if len(data) < 100 {
		t.Fatalf("PDF output suspiciously small: %d bytes", len(data))
	}
	if string(data[:4]) != "%PDF" {
		t.Fatalf("output is not a valid PDF (missing %%PDF header), got: %q", string(data[:8]))
	}
	t.Logf("PDF generated successfully: %d bytes", len(data))
}
