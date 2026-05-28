package ai_test

import (
	"encoding/json"
	"testing"

	"github.com/anomalyco/resume-reviewer/backend/internal/ai"
	"github.com/stretchr/testify/assert"
)

func TestWeightsSumToOne(t *testing.T) {
	sum := 0.0
	for _, c := range ai.AllCategories() {
		sum += ai.Weight(c)
	}
	assert.InDelta(t, 1.0, sum, 0.0001)
}

func TestBreakdown_OverallScore(t *testing.T) {
	cases := []struct {
		name string
		b    ai.Breakdown
		want int
	}{
		{"all 100", ai.Breakdown{100, 100, 100, 100, 100, 100}, 100},
		{"all 0", ai.Breakdown{0, 0, 0, 0, 0, 0}, 0},
		{
			"weighted",
			// 80*.25 + 75*.20 + 70*.20 + 80*.15 + 90*.15 + 70*.05 = 77.5 -> 78
			ai.Breakdown{Impact: 80, SkillsMatch: 75, ExperienceRelevance: 70, Clarity: 80, ATSFriendliness: 90, StructureLength: 70},
			78,
		},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			assert.Equal(t, tc.want, tc.b.OverallScore())
		})
	}
}

func TestResponseJSONSchema_Wellformed(t *testing.T) {
	schema := ai.ResponseJSONSchema()
	bs, err := json.Marshal(schema)
	assert.NoError(t, err)
	assert.NotEmpty(t, bs)

	// Sanity: required fields & strict
	assert.Equal(t, false, schema["additionalProperties"])
	props, ok := schema["properties"].(map[string]any)
	assert.True(t, ok)
	for _, key := range []string{"verdict", "breakdown", "strengths", "weaknesses", "actionableFeedback"} {
		_, exists := props[key]
		assert.True(t, exists, "schema missing property %q", key)
	}
}
