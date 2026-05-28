// Package ai contains the AI client, prompt construction, rubric, and JSON schema.
package ai

// Category identifies a rubric category.
type Category string

const (
	CategoryImpact          Category = "impact"
	CategorySkillsMatch     Category = "skillsMatch"
	CategoryExperience      Category = "experienceRelevance"
	CategoryClarity         Category = "clarity"
	CategoryATSFriendliness Category = "atsFriendliness"
	CategoryStructureLength Category = "structureLength"
)

// Weight returns the weight (0..1) for each rubric category. Sum is 1.0.
func Weight(c Category) float64 {
	switch c {
	case CategoryImpact:
		return 0.25
	case CategorySkillsMatch:
		return 0.20
	case CategoryExperience:
		return 0.20
	case CategoryClarity:
		return 0.15
	case CategoryATSFriendliness:
		return 0.15
	case CategoryStructureLength:
		return 0.05
	}
	return 0
}

// AllCategories enumerates rubric categories in display order.
func AllCategories() []Category {
	return []Category{
		CategoryImpact,
		CategorySkillsMatch,
		CategoryExperience,
		CategoryClarity,
		CategoryATSFriendliness,
		CategoryStructureLength,
	}
}

// Breakdown is the per-category score map (0-100 each).
type Breakdown struct {
	Impact              int `json:"impact"`
	SkillsMatch         int `json:"skillsMatch"`
	ExperienceRelevance int `json:"experienceRelevance"`
	Clarity             int `json:"clarity"`
	ATSFriendliness     int `json:"atsFriendliness"`
	StructureLength     int `json:"structureLength"`
}

// OverallScore returns the rubric-weighted overall score (0-100), rounded.
func (b Breakdown) OverallScore() int {
	sum := float64(b.Impact)*Weight(CategoryImpact) +
		float64(b.SkillsMatch)*Weight(CategorySkillsMatch) +
		float64(b.ExperienceRelevance)*Weight(CategoryExperience) +
		float64(b.Clarity)*Weight(CategoryClarity) +
		float64(b.ATSFriendliness)*Weight(CategoryATSFriendliness) +
		float64(b.StructureLength)*Weight(CategoryStructureLength)
	return int(sum + 0.5)
}
