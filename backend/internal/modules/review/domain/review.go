// Package domain contains the review module's pure domain types.
package domain

import (
	"errors"
	"time"

	"github.com/anomalyco/resume-reviewer/backend/internal/ai"
	"github.com/anomalyco/resume-reviewer/backend/internal/analyze"
)

// Role enumerates supported target roles.
type Role string

const (
	RoleSWE      Role = "SWE"
	RoleDevOps   Role = "DevOps-SRE"
	RoleData     Role = "Data-ML"
	RoleSecurity Role = "Security"
	RolePM       Role = "PM-Tech"
)

// AllRoles returns all supported roles.
func AllRoles() []Role { return []Role{RoleSWE, RoleDevOps, RoleData, RoleSecurity, RolePM} }

// ValidRole reports whether r is a known role.
func ValidRole(r Role) bool {
	for _, x := range AllRoles() {
		if x == r {
			return true
		}
	}
	return false
}

// Level enumerates supported seniority levels.
type Level string

const (
	LevelJunior Level = "Junior"
	LevelMid    Level = "Mid"
	LevelSenior Level = "Senior"
	LevelStaff  Level = "Staff"
)

// AllLevels returns all supported levels.
func AllLevels() []Level { return []Level{LevelJunior, LevelMid, LevelSenior, LevelStaff} }

// ValidLevel reports whether l is a known level.
func ValidLevel(l Level) bool {
	for _, x := range AllLevels() {
		if x == l {
			return true
		}
	}
	return false
}

// Review is the complete review record persisted after scoring.
type Review struct {
	ID                   string               `json:"id"`
	CreatedAt            time.Time            `json:"createdAt"`
	Role                 Role                 `json:"role"`
	Level                Level                `json:"level"`
	OverallScore         int                  `json:"overallScore"`
	Verdict              string               `json:"verdict"`
	Breakdown            ai.Breakdown         `json:"breakdown"`
	Strengths            []string             `json:"strengths"`
	Weaknesses           []string             `json:"weaknesses"`
	ActionableFeedback   []ai.ActionableItem  `json:"actionableFeedback"`
	JDAlignment          *analyze.JDAlignment `json:"jdAlignment,omitempty"`
	JDAlignmentNotes     string               `json:"jdAlignmentNotes,omitempty"`
	DeterministicSignals analyze.Signals      `json:"deterministicSignals"`
	// OriginalText is the extracted resume text retained in-memory so that
	// downstream actions (e.g. optimized CV generation) can run without
	// requiring the user to re-upload. Not exposed in API responses.
	OriginalText string `json:"-"`
}

// Common domain errors.
var (
	ErrNotFound     = errors.New("review not found")
	ErrInvalidInput = errors.New("invalid input")
	ErrScannedPDF   = errors.New("pdf appears scanned or contains too little text")
	ErrTooManyPages = errors.New("pdf exceeds page limit")
	ErrUploadTooBig = errors.New("upload exceeds size limit")
)
