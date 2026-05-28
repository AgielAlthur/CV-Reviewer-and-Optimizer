package pdf

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"strings"

	pdflib "github.com/ledongthuc/pdf"
)

// LedongthucExtractor uses github.com/ledongthuc/pdf (pure Go, no CGO).
type LedongthucExtractor struct{}

// NewLedongthucExtractor returns a new pure-Go extractor.
func NewLedongthucExtractor() *LedongthucExtractor { return &LedongthucExtractor{} }

// Extract parses the given PDF bytes and returns text per page.
func (e *LedongthucExtractor) Extract(_ context.Context, data []byte) (Document, error) {
	if len(data) == 0 {
		return Document{}, errors.New("empty pdf data")
	}

	r, err := pdflib.NewReader(bytes.NewReader(data), int64(len(data)))
	if err != nil {
		return Document{}, fmt.Errorf("open pdf: %w", err)
	}

	totalPages := r.NumPage()
	pages := make([]Page, 0, totalPages)
	var fullText strings.Builder

	for i := 1; i <= totalPages; i++ {
		p := r.Page(i)
		if p.V.IsNull() {
			continue
		}

		// Build a font map; required by GetPlainText.
		fonts := make(map[string]*pdflib.Font)
		for _, name := range p.Fonts() {
			f := p.Font(name)
			fonts[name] = &f
		}

		text, err := p.GetPlainText(fonts)
		if err != nil {
			// Fall back to row-based extraction on error.
			text = rowsToText(p, fonts)
		}

		words := extractWords(p, fonts)

		page := Page{
			Number: i,
			Text:   text,
			Words:  words,
		}
		pages = append(pages, page)
		fullText.WriteString(text)
		fullText.WriteString("\n")
	}

	return Document{
		Pages:    pages,
		FullText: fullText.String(),
	}, nil
}

// extractWords pulls per-token coordinates using the row API.
func extractWords(p pdflib.Page, fonts map[string]*pdflib.Font) []Word {
	rows, err := p.GetTextByRow()
	if err != nil {
		return nil
	}
	out := make([]Word, 0, 64)
	for _, row := range rows {
		for _, t := range row.Content {
			txt := strings.TrimSpace(t.S)
			if txt == "" {
				continue
			}
			out = append(out, Word{
				Text:      txt,
				X:         t.X,
				Y:         t.Y,
				HasCoords: true,
			})
		}
	}
	_ = fonts
	return out
}

func rowsToText(p pdflib.Page, _ map[string]*pdflib.Font) string {
	rows, err := p.GetTextByRow()
	if err != nil {
		return ""
	}
	var b strings.Builder
	for _, row := range rows {
		for _, t := range row.Content {
			b.WriteString(t.S)
		}
		b.WriteString("\n")
	}
	return b.String()
}
