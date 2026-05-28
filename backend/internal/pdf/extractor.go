// Package pdf provides PDF text extraction.
package pdf

import "context"

// Word is a single text token with optional positional info.
// X is the horizontal coordinate of the word's left edge (PDF points).
// When the underlying library cannot provide coordinates, X is 0 and HasCoords is false.
type Word struct {
	Text      string
	X         float64
	Y         float64
	HasCoords bool
}

// Page represents the extracted content of a single PDF page.
type Page struct {
	Number int
	Text   string
	Words  []Word
}

// Document is the result of extracting text from a PDF.
type Document struct {
	Pages    []Page
	FullText string
}

// Extractor extracts text (and where available, positional info) from a PDF.
type Extractor interface {
	Extract(ctx context.Context, data []byte) (Document, error)
}
