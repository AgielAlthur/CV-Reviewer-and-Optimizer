package usecase

import (
	"context"
	"fmt"
	"strings"
)

// ExportReport returns the rendered report for a given review id and format ("md" or "pdf").
func (i *Impl) ExportReport(ctx context.Context, id, format string) ([]byte, string, string, error) {
	rev, err := i.repo.Get(ctx, id)
	if err != nil {
		return nil, "", "", err
	}
	switch strings.ToLower(format) {
	case "", "md", "markdown":
		data, err := i.report.RenderMarkdown(rev)
		if err != nil {
			return nil, "", "", err
		}
		return data, "text/markdown; charset=utf-8", fmt.Sprintf("%s.md", rev.ID), nil
	case "pdf":
		data, err := i.report.RenderPDF(rev)
		if err != nil {
			return nil, "", "", err
		}
		return data, "application/pdf", fmt.Sprintf("%s.pdf", rev.ID), nil
	default:
		return nil, "", "", fmt.Errorf("unsupported format %q", format)
	}
}
