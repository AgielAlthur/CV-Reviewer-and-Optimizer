// Package rest contains the HTTP delivery layer for the review module.
package rest

import (
	"errors"
	"fmt"
	"io"
	"net/http"
	"runtime/debug"
	"strings"

	"github.com/anomalyco/resume-reviewer/backend/internal/modules/review/domain"
	"github.com/anomalyco/resume-reviewer/backend/internal/modules/review/usecase"
	"github.com/anomalyco/resume-reviewer/backend/internal/report"
	"github.com/labstack/echo/v4"
	"github.com/sirupsen/logrus"
)

// Handler is the HTTP handler set for the review module.
type Handler struct {
	uc       usecase.UseCase
	renderer report.Renderer
	log      *logrus.Logger
}

// NewHandler constructs a Handler.
func NewHandler(uc usecase.UseCase, renderer report.Renderer, log *logrus.Logger) *Handler {
	return &Handler{uc: uc, renderer: renderer, log: log}
}

type errorResponse struct {
	Error string `json:"error"`
	Code  string `json:"code,omitempty"`
}

func writeErr(c echo.Context, status int, code, msg string) error {
	return c.JSON(status, errorResponse{Error: msg, Code: code})
}

// Create handles POST /api/v1/reviews (multipart).
func (h *Handler) Create(c echo.Context) error {
	role := domain.Role(strings.TrimSpace(c.FormValue("role")))
	level := domain.Level(strings.TrimSpace(c.FormValue("level")))
	jd := c.FormValue("jobDescription")

	fileHeader, err := c.FormFile("file")
	if err != nil {
		return writeErr(c, http.StatusBadRequest, "missing_file", "form field 'file' is required (PDF)")
	}
	f, err := fileHeader.Open()
	if err != nil {
		return writeErr(c, http.StatusBadRequest, "open_file", "could not open uploaded file")
	}
	defer f.Close()
	data, err := io.ReadAll(f)
	if err != nil {
		return writeErr(c, http.StatusBadRequest, "read_file", "could not read uploaded file")
	}

	rev, err := h.uc.Create(c.Request().Context(), usecase.CreateInput{
		PDFData:        data,
		Role:           role,
		Level:          level,
		JobDescription: jd,
	})
	if err != nil {
		return h.mapError(c, err)
	}
	return c.JSON(http.StatusOK, rev)
}

// Get handles GET /api/v1/reviews/:id.
func (h *Handler) Get(c echo.Context) error {
	id := c.Param("id")
	rev, err := h.uc.GetByID(c.Request().Context(), id)
	if err != nil {
		return h.mapError(c, err)
	}
	return c.JSON(http.StatusOK, rev)
}

// Report handles GET /api/v1/reviews/:id/report?format=md|pdf.
func (h *Handler) Report(c echo.Context) error {
	id := c.Param("id")
	format := c.QueryParam("format")

	var (
		data []byte
		ct   string
		fn   string
		err  error
	)
	func() {
		defer func() {
			if r := recover(); r != nil {
				h.log.WithFields(logrus.Fields{
					"review_id": id,
					"format":    format,
					"panic":     r,
					"stack":     string(debug.Stack()),
				}).Error("panic while rendering report")
				err = fmt.Errorf("internal rendering error: %v", r)
			}
		}()
		data, ct, fn, err = h.uc.ExportReport(c.Request().Context(), id, format)
	}()
	if err != nil {
		h.log.WithError(err).WithFields(logrus.Fields{
			"review_id": id,
			"format":    format,
		}).Error("failed to export report")
		return h.mapError(c, err)
	}
	c.Response().Header().Set("Content-Disposition", "attachment; filename=\""+fn+"\"")
	return c.Blob(http.StatusOK, ct, data)
}

// Health handles GET /api/v1/health.
func (h *Handler) Health(c echo.Context) error {
	return c.JSON(http.StatusOK, map[string]string{"status": "ok"})
}

// OptimizeCV handles POST /api/v1/reviews/:id/optimize.
// Returns the AI-generated optimized resume as markdown text in JSON.
func (h *Handler) OptimizeCV(c echo.Context) error {
	id := c.Param("id")
	text, err := h.uc.OptimizeCV(c.Request().Context(), id)
	if err != nil {
		h.log.WithError(err).WithField("review_id", id).Error("failed to optimize cv")
		return h.mapError(c, err)
	}
	return c.JSON(http.StatusOK, map[string]string{"text": text})
}

type renderTextPDFReq struct {
	Content string `json:"content"`
	Title   string `json:"title"`
}

// RenderTextPDF handles POST /api/v1/render/text-pdf.
// Accepts arbitrary text content (typically an AI-generated optimized resume)
// and returns it as a downloadable PDF. Bypasses the review repository so the
// frontend can render any text it holds locally.
func (h *Handler) RenderTextPDF(c echo.Context) error {
	var req renderTextPDFReq
	if err := c.Bind(&req); err != nil {
		return writeErr(c, http.StatusBadRequest, "invalid_input", "invalid JSON body")
	}
	if strings.TrimSpace(req.Content) == "" {
		return writeErr(c, http.StatusBadRequest, "invalid_input", "content is required")
	}
	title := strings.TrimSpace(req.Title)
	if title == "" {
		title = "Optimized Resume"
	}

	var (
		data []byte
		err  error
	)
	func() {
		defer func() {
			if r := recover(); r != nil {
				h.log.WithFields(logrus.Fields{
					"panic": r,
					"stack": string(debug.Stack()),
				}).Error("panic while rendering text pdf")
				err = fmt.Errorf("internal rendering error: %v", r)
			}
		}()
		data, err = h.renderer.RenderTextPDF(req.Content, title)
	}()
	if err != nil {
		h.log.WithError(err).Error("failed to render text pdf")
		return writeErr(c, http.StatusInternalServerError, "internal", "failed to render pdf")
	}
	c.Response().Header().Set("Content-Disposition", "attachment; filename=\"optimized-resume.pdf\"")
	return c.Blob(http.StatusOK, "application/pdf", data)
}

func (h *Handler) mapError(c echo.Context, err error) error {
	switch {
	case errors.Is(err, domain.ErrNotFound):
		return writeErr(c, http.StatusNotFound, "not_found", "review not found or expired")
	case errors.Is(err, domain.ErrInvalidInput):
		return writeErr(c, http.StatusBadRequest, "invalid_input", err.Error())
	case errors.Is(err, domain.ErrScannedPDF):
		return writeErr(c, http.StatusUnprocessableEntity, "scanned_pdf", "PDF appears scanned or contains too little extractable text")
	case errors.Is(err, domain.ErrTooManyPages):
		return writeErr(c, http.StatusUnprocessableEntity, "too_many_pages", "PDF exceeds page limit")
	case errors.Is(err, domain.ErrUploadTooBig):
		return writeErr(c, http.StatusRequestEntityTooLarge, "upload_too_big", "PDF exceeds size limit")
	default:
		h.log.WithError(err).Error("unhandled error in review delivery")
		return writeErr(c, http.StatusInternalServerError, "internal", "internal server error")
	}
}
