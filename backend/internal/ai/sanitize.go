package ai

import (
	"strings"
	"unicode/utf8"

	"golang.org/x/text/encoding/charmap"
)

// asciiFallbackE2_80 handles cases where the third character of an "â€?"
// mojibake sequence has been further normalized from a cp1252-mapped
// character into a plain ASCII equivalent. For example, some models
// emit `â€"` with a straight ASCII double quote (U+0022) instead of the
// curly `â€”` (U+201D = cp1252 0x94 = original em dash byte). When that
// happens the strict byte-reversal path below cannot recover the original
// codepoint, so we fall back to this heuristic table for the handful of
// punctuation marks that account for nearly all cases in resume text.
var asciiFallbackE2_80 = map[rune]rune{
	'"':  '\u2014', // em dash — (most common variant in qwen2.5/local models)
	'\'': '\u2019', // right single quote / apostrophe ’
	'-':  '\u2013', // en dash –
	'.':  '\u2026', // ellipsis …
	'*':  '\u2022', // bullet •
}

// SanitizeUTF8 reverses double-encoding mojibake where UTF-8 bytes were
// interpreted as Windows-1252 and re-encoded as UTF-8. It is safe to call
// on any string; clean input is returned unchanged via a fast-path check.
//
// The function targets the three byte-prefix patterns that cover virtually
// every real-world case:
//
//   - 0xE2 0x80 xx -> general punctuation block (em/en dash, smart quotes,
//     ellipsis, bullet, etc.)
//   - 0xC3 xx     -> Latin-1 letters in U+00C0..U+00FF (accented chars)
//   - 0xC2 xx     -> Latin-1 punctuation in U+0080..U+00BF (nbsp, copyright,
//     degree, etc.)
//
// For each detected prefix the second/third character is encoded back to
// its cp1252 byte. If that byte is a valid UTF-8 continuation byte
// (0x80..0xBF), the original 2- or 3-byte UTF-8 sequence is reconstructed
// and decoded to the intended rune. For the 0xE2 0x80 prefix we also
// consult asciiFallbackE2_80 when the strict path fails, since some
// models/pipelines further normalize the third byte into a plain ASCII
// character.
func SanitizeUTF8(s string) string {
	if s == "" {
		return s
	}
	if !strings.ContainsAny(s, "\u00e2\u00c3\u00c2") {
		return s
	}

	enc := charmap.Windows1252.NewEncoder()
	cp1252Byte := func(r rune) (byte, bool) {
		out, err := enc.String(string(r))
		if err == nil && len(out) == 1 {
			return out[0], true
		}
		// cp1252 leaves five slots undefined (0x81, 0x8D, 0x8F, 0x90, 0x9D);
		// in practice the original UTF-8 continuation byte passes through
		// as the matching C1 control codepoint, so accept those directly.
		if r >= 0x0080 && r <= 0x009F {
			return byte(r), true
		}
		return 0, false
	}

	runes := []rune(s)
	var b strings.Builder
	b.Grow(len(s))

	for i := 0; i < len(runes); i++ {
		r := runes[i]

		// 3-byte UTF-8 mojibake prefixed by "â€" (U+00E2 U+20AC).
		if r == 0x00E2 && i+2 < len(runes) && runes[i+1] == 0x20AC {
			third := runes[i+2]
			if b3, ok := cp1252Byte(third); ok && b3 >= 0x80 && b3 <= 0xBF {
				orig, sz := utf8.DecodeRune([]byte{0xE2, 0x80, b3})
				if sz == 3 && orig != utf8.RuneError {
					b.WriteRune(orig)
					i += 2
					continue
				}
			}
			if fb, ok := asciiFallbackE2_80[third]; ok {
				b.WriteRune(fb)
				i += 2
				continue
			}
		}

		// 2-byte UTF-8 mojibake prefixed by "Ã" (U+00C3) -> Latin-1 letters.
		if r == 0x00C3 && i+1 < len(runes) {
			if b2, ok := cp1252Byte(runes[i+1]); ok && b2 >= 0x80 && b2 <= 0xBF {
				orig, sz := utf8.DecodeRune([]byte{0xC3, b2})
				if sz == 2 && orig != utf8.RuneError {
					b.WriteRune(orig)
					i++
					continue
				}
			}
		}

		// 2-byte UTF-8 mojibake prefixed by "Â" (U+00C2) -> Latin-1 punctuation.
		if r == 0x00C2 && i+1 < len(runes) {
			if b2, ok := cp1252Byte(runes[i+1]); ok && b2 >= 0x80 && b2 <= 0xBF {
				orig, sz := utf8.DecodeRune([]byte{0xC2, b2})
				if sz == 2 && orig != utf8.RuneError {
					b.WriteRune(orig)
					i++
					continue
				}
			}
		}

		b.WriteRune(r)
	}
	return b.String()
}
