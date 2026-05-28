package ai

// ScoreResponse is the structured AI response.
type ScoreResponse struct {
	Verdict            string           `json:"verdict"`
	Breakdown          Breakdown        `json:"breakdown"`
	Strengths          []string         `json:"strengths"`
	Weaknesses         []string         `json:"weaknesses"`
	ActionableFeedback []ActionableItem `json:"actionableFeedback"`
	JDAlignmentNotes   string           `json:"jdAlignmentNotes,omitempty"`
}

// ActionableItem is a single piece of rewrite-quality feedback.
type ActionableItem struct {
	Section        string `json:"section"`
	Issue          string `json:"issue"`
	Suggestion     string `json:"suggestion"`
	ExampleRewrite string `json:"exampleRewrite,omitempty"`
}

// ResponseJSONSchema returns the JSON schema enforced via OpenAI structured outputs.
// Kept as a map so we can serialize it directly with the OpenAI SDK.
func ResponseJSONSchema() map[string]any {
	intScore := map[string]any{
		"type":    "integer",
		"minimum": 0,
		"maximum": 100,
	}
	return map[string]any{
		"type":                 "object",
		"additionalProperties": false,
		"required": []string{
			"verdict", "breakdown", "strengths", "weaknesses", "actionableFeedback",
		},
		"properties": map[string]any{
			"verdict": map[string]any{
				"type":      "string",
				"minLength": 1,
				"maxLength": 400,
			},
			"breakdown": map[string]any{
				"type":                 "object",
				"additionalProperties": false,
				"required": []string{
					"impact", "skillsMatch", "experienceRelevance",
					"clarity", "atsFriendliness", "structureLength",
				},
				"properties": map[string]any{
					"impact":              intScore,
					"skillsMatch":         intScore,
					"experienceRelevance": intScore,
					"clarity":             intScore,
					"atsFriendliness":     intScore,
					"structureLength":     intScore,
				},
			},
			"strengths": map[string]any{
				"type":     "array",
				"maxItems": 8,
				"items":    map[string]any{"type": "string"},
			},
			"weaknesses": map[string]any{
				"type":     "array",
				"maxItems": 8,
				"items":    map[string]any{"type": "string"},
			},
			"actionableFeedback": map[string]any{
				"type":     "array",
				"maxItems": 15,
				"items": map[string]any{
					"type":                 "object",
					"additionalProperties": false,
					"required":             []string{"section", "issue", "suggestion"},
					"properties": map[string]any{
						"section":        map[string]any{"type": "string"},
						"issue":          map[string]any{"type": "string"},
						"suggestion":     map[string]any{"type": "string"},
						"exampleRewrite": map[string]any{"type": "string"},
					},
				},
			},
			"jdAlignmentNotes": map[string]any{"type": "string"},
		},
	}
}
