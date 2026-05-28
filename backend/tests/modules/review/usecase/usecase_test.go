package usecase_test

import (
	"context"
	"errors"
	"strings"
	"testing"

	"github.com/anomalyco/resume-reviewer/backend/internal/ai"
	"github.com/anomalyco/resume-reviewer/backend/internal/config"
	"github.com/anomalyco/resume-reviewer/backend/internal/modules/review/domain"
	"github.com/anomalyco/resume-reviewer/backend/internal/modules/review/repository"
	"github.com/anomalyco/resume-reviewer/backend/internal/modules/review/usecase"
	"github.com/anomalyco/resume-reviewer/backend/internal/pdf"
	"github.com/anomalyco/resume-reviewer/backend/tests/modules/review/mocks"
	"github.com/sirupsen/logrus"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func newTestUseCase(t *testing.T, ext pdf.Extractor, aiClient ai.Client) (usecase.UseCase, repository.Repository) {
	t.Helper()
	cfg := &config.Config{
		MaxUploadMB:       5,
		MaxPages:          5,
		MinExtractedChars: 50,
		ReviewTTLMinutes:  30,
	}
	log := logrus.New()
	log.SetLevel(logrus.PanicLevel)
	repo := repository.NewMemoryRepository(60 * 1_000_000_000) // 60s TTL is plenty for tests
	uc := usecase.New(cfg, log, ext, aiClient, repo, mocks.NoopRenderer{})
	return uc, repo
}

func validResumeText() string {
	return strings.Repeat("Built scalable APIs and reduced latency by 30%. ", 20)
}

func TestCreate_HappyPath(t *testing.T) {
	doc := pdf.Document{
		Pages:    []pdf.Page{{Number: 1, Text: validResumeText()}},
		FullText: validResumeText(),
	}
	ext := &mocks.Extractor{Doc: doc}
	aiClient := &mocks.AIClient{Resp: ai.ScoreResponse{
		Verdict: "solid mid-level resume",
		Breakdown: ai.Breakdown{
			Impact: 80, SkillsMatch: 75, ExperienceRelevance: 70,
			Clarity: 80, ATSFriendliness: 90, StructureLength: 70,
		},
		Strengths:          []string{"strong impact"},
		Weaknesses:         []string{"missing summary"},
		ActionableFeedback: []ai.ActionableItem{{Section: "Experience", Issue: "no metrics", Suggestion: "add metrics"}},
	}}

	uc, repo := newTestUseCase(t, ext, aiClient)

	rev, err := uc.Create(context.Background(), usecase.CreateInput{
		PDFData: []byte("%PDF-1.4 stub"),
		Role:    domain.RoleSWE,
		Level:   domain.LevelMid,
	})
	require.NoError(t, err)
	assert.NotEmpty(t, rev.ID)
	assert.True(t, strings.HasPrefix(rev.ID, "rev_"))
	assert.Equal(t, rev.OverallScore, rev.Breakdown.OverallScore())
	assert.Equal(t, 78, rev.OverallScore) // weighted: 80*.25+75*.20+70*.20+80*.15+90*.15+70*.05 = 77.5 -> 78
	assert.Equal(t, "solid mid-level resume", rev.Verdict)
	assert.Nil(t, rev.JDAlignment)

	got, err := repo.Get(context.Background(), rev.ID)
	require.NoError(t, err)
	assert.Equal(t, rev.ID, got.ID)
}

func TestCreate_InvalidRole(t *testing.T) {
	uc, _ := newTestUseCase(t, &mocks.Extractor{}, &mocks.AIClient{})
	_, err := uc.Create(context.Background(), usecase.CreateInput{
		PDFData: []byte("x"),
		Role:    "Astronaut",
		Level:   domain.LevelMid,
	})
	require.Error(t, err)
	assert.ErrorIs(t, err, domain.ErrInvalidInput)
}

func TestCreate_InvalidLevel(t *testing.T) {
	uc, _ := newTestUseCase(t, &mocks.Extractor{}, &mocks.AIClient{})
	_, err := uc.Create(context.Background(), usecase.CreateInput{
		PDFData: []byte("x"),
		Role:    domain.RoleSWE,
		Level:   "Guru",
	})
	assert.ErrorIs(t, err, domain.ErrInvalidInput)
}

func TestCreate_EmptyFile(t *testing.T) {
	uc, _ := newTestUseCase(t, &mocks.Extractor{}, &mocks.AIClient{})
	_, err := uc.Create(context.Background(), usecase.CreateInput{
		Role:  domain.RoleSWE,
		Level: domain.LevelMid,
	})
	assert.ErrorIs(t, err, domain.ErrInvalidInput)
}

func TestCreate_UploadTooBig(t *testing.T) {
	uc, _ := newTestUseCase(t, &mocks.Extractor{}, &mocks.AIClient{})
	big := make([]byte, 6*1024*1024)
	_, err := uc.Create(context.Background(), usecase.CreateInput{
		PDFData: big,
		Role:    domain.RoleSWE,
		Level:   domain.LevelMid,
	})
	assert.ErrorIs(t, err, domain.ErrUploadTooBig)
}

func TestCreate_TooManyPages(t *testing.T) {
	pages := make([]pdf.Page, 6)
	for i := range pages {
		pages[i] = pdf.Page{Number: i + 1, Text: validResumeText()}
	}
	doc := pdf.Document{Pages: pages, FullText: validResumeText()}
	uc, _ := newTestUseCase(t, &mocks.Extractor{Doc: doc}, &mocks.AIClient{})
	_, err := uc.Create(context.Background(), usecase.CreateInput{
		PDFData: []byte("x"),
		Role:    domain.RoleSWE,
		Level:   domain.LevelMid,
	})
	assert.ErrorIs(t, err, domain.ErrTooManyPages)
}

func TestCreate_ScannedPDF(t *testing.T) {
	doc := pdf.Document{Pages: []pdf.Page{{Number: 1, Text: "abc"}}, FullText: "abc"}
	uc, _ := newTestUseCase(t, &mocks.Extractor{Doc: doc}, &mocks.AIClient{})
	_, err := uc.Create(context.Background(), usecase.CreateInput{
		PDFData: []byte("x"),
		Role:    domain.RoleSWE,
		Level:   domain.LevelMid,
	})
	assert.ErrorIs(t, err, domain.ErrScannedPDF)
}

func TestCreate_ExtractorError(t *testing.T) {
	ext := &mocks.Extractor{Err: errors.New("boom")}
	uc, _ := newTestUseCase(t, ext, &mocks.AIClient{})
	_, err := uc.Create(context.Background(), usecase.CreateInput{
		PDFData: []byte("x"),
		Role:    domain.RoleSWE,
		Level:   domain.LevelMid,
	})
	assert.ErrorIs(t, err, domain.ErrInvalidInput)
}

func TestCreate_AIError(t *testing.T) {
	doc := pdf.Document{Pages: []pdf.Page{{Number: 1, Text: validResumeText()}}, FullText: validResumeText()}
	uc, _ := newTestUseCase(t, &mocks.Extractor{Doc: doc}, &mocks.AIClient{Err: errors.New("rate limited")})
	_, err := uc.Create(context.Background(), usecase.CreateInput{
		PDFData: []byte("x"),
		Role:    domain.RoleSWE,
		Level:   domain.LevelMid,
	})
	require.Error(t, err)
	assert.Contains(t, err.Error(), "ai scoring")
}

func TestCreate_WithJD_SetsAlignment(t *testing.T) {
	resume := "Built Go services with Postgres and Kubernetes. " + validResumeText()
	doc := pdf.Document{Pages: []pdf.Page{{Number: 1, Text: resume}}, FullText: resume}
	ext := &mocks.Extractor{Doc: doc}
	aiClient := &mocks.AIClient{Resp: ai.ScoreResponse{
		Verdict: "ok",
		Breakdown: ai.Breakdown{
			Impact: 60, SkillsMatch: 60, ExperienceRelevance: 60,
			Clarity: 60, ATSFriendliness: 60, StructureLength: 60,
		},
	}}
	uc, _ := newTestUseCase(t, ext, aiClient)
	rev, err := uc.Create(context.Background(), usecase.CreateInput{
		PDFData:        []byte("x"),
		Role:           domain.RoleSWE,
		Level:          domain.LevelSenior,
		JobDescription: "Looking for Go engineer with Postgres and Kubernetes experience.",
	})
	require.NoError(t, err)
	require.NotNil(t, rev.JDAlignment)
	assert.NotEmpty(t, rev.JDAlignment.MatchedKeywords)
}

func TestGetByID_NotFound(t *testing.T) {
	uc, _ := newTestUseCase(t, &mocks.Extractor{}, &mocks.AIClient{})
	_, err := uc.GetByID(context.Background(), "rev_missing")
	assert.ErrorIs(t, err, domain.ErrNotFound)
}

func TestExportReport_FormatRouting(t *testing.T) {
	doc := pdf.Document{Pages: []pdf.Page{{Number: 1, Text: validResumeText()}}, FullText: validResumeText()}
	uc, _ := newTestUseCase(t, &mocks.Extractor{Doc: doc}, &mocks.AIClient{Resp: ai.ScoreResponse{
		Verdict: "ok",
		Breakdown: ai.Breakdown{Impact: 50, SkillsMatch: 50, ExperienceRelevance: 50,
			Clarity: 50, ATSFriendliness: 50, StructureLength: 50},
	}})
	rev, err := uc.Create(context.Background(), usecase.CreateInput{
		PDFData: []byte("x"), Role: domain.RoleSWE, Level: domain.LevelMid,
	})
	require.NoError(t, err)

	cases := []struct {
		format     string
		wantCT     string
		wantSuffix string
	}{
		{"md", "text/markdown; charset=utf-8", ".md"},
		{"markdown", "text/markdown; charset=utf-8", ".md"},
		{"", "text/markdown; charset=utf-8", ".md"},
		{"pdf", "application/pdf", ".pdf"},
	}
	for _, tc := range cases {
		t.Run(tc.format, func(t *testing.T) {
			data, ct, fn, err := uc.ExportReport(context.Background(), rev.ID, tc.format)
			require.NoError(t, err)
			assert.Equal(t, tc.wantCT, ct)
			assert.True(t, strings.HasSuffix(fn, tc.wantSuffix))
			assert.NotEmpty(t, data)
		})
	}

	_, _, _, err = uc.ExportReport(context.Background(), rev.ID, "docx")
	assert.Error(t, err)

	_, _, _, err = uc.ExportReport(context.Background(), "rev_missing", "md")
	assert.ErrorIs(t, err, domain.ErrNotFound)
}
