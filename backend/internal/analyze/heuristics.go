// Package analyze provides deterministic, evidence-based signals derived from
// extracted resume text. These signals are fed to the AI as facts and surfaced
// to the user for transparency.
package analyze

import (
	"regexp"
	"sort"
	"strings"

	"github.com/anomalyco/resume-reviewer/backend/internal/pdf"
)

// Signals captures deterministic heuristic results.
type Signals struct {
	PageCount             int      `json:"pageCount"`
	WordCount             int      `json:"wordCount"`
	BulletCount           int      `json:"bulletCount"`
	QuantifiedBulletRatio float64  `json:"quantifiedBulletRatio"`
	StrongActionVerbRatio float64  `json:"strongActionVerbRatio"`
	SuspectedMultiColumn  bool     `json:"suspectedMultiColumn"`
	DetectedSections      []string `json:"detectedSections"`
	PIIFlags              []string `json:"piiFlags"`
	HasEmail              bool     `json:"hasEmail"`
	HasPhone              bool     `json:"hasPhone"`
	HasLinkedIn           bool     `json:"hasLinkedIn"`
	HasStreetAddress      bool     `json:"hasStreetAddress"`
}

// JDAlignment captures keyword overlap between resume text and a JD.
type JDAlignment struct {
	MatchedKeywords []string `json:"matchedKeywords"`
	MissingKeywords []string `json:"missingKeywords"`
	Coverage        float64  `json:"coverage"`
}

var (
	bulletPrefixRE = regexp.MustCompile(`(?m)^[\s]*[\x{2022}\x{25E6}\x{25AA}\x{2023}\x{2043}\x{2219}\-\*\x{00B7}]\s+`)
	numberRE       = regexp.MustCompile(`\d`)
	percentRE      = regexp.MustCompile(`%|percent|pct`)
	moneyRE        = regexp.MustCompile(`\$\s?\d|usd|eur|gbp`)
	emailRE        = regexp.MustCompile(`(?i)[a-z0-9._%+\-]+@[a-z0-9.\-]+\.[a-z]{2,}`)
	phoneRE        = regexp.MustCompile(`(?:\+?\d{1,3}[\s\-\.]?)?(?:\(?\d{2,4}\)?[\s\-\.]?){2,4}\d{2,4}`)
	linkedinRE     = regexp.MustCompile(`(?i)linkedin\.com/(in|pub)/[a-z0-9\-_/]+`)
	streetRE       = regexp.MustCompile(`(?i)\b\d{1,5}\s+([A-Z][a-z]+\s){1,3}(street|st|avenue|ave|road|rd|blvd|boulevard|drive|dr|lane|ln|way|court|ct)\b`)
	dobRE          = regexp.MustCompile(`(?i)\b(date of birth|dob|d\.o\.b\.?|born\s+on)\b`)
	maritalRE      = regexp.MustCompile(`(?i)\bmarital\s+status\b|\b(single|married|divorced|widowed)\b\s*(\||,|$)`)
	nationalityRE  = regexp.MustCompile(`(?i)\bnationality\b|\b(gender|sex)\s*[:\-]`)
	photoHintRE    = regexp.MustCompile(`(?i)\b(photo|photograph|headshot)\b`)
)

// sectionPatterns maps the section name (normalized) to a regex matching it.
var sectionPatterns = []struct {
	name    string
	pattern *regexp.Regexp
}{
	{"Summary", regexp.MustCompile(`(?i)(?m)^\s*(professional\s+summary|summary|profile|objective)\s*$`)},
	{"Experience", regexp.MustCompile(`(?i)(?m)^\s*(experience|work\s+experience|professional\s+experience|employment(\s+history)?)\s*$`)},
	{"Education", regexp.MustCompile(`(?i)(?m)^\s*education\s*$`)},
	{"Skills", regexp.MustCompile(`(?i)(?m)^\s*(skills|technical\s+skills|core\s+competencies)\s*$`)},
	{"Projects", regexp.MustCompile(`(?i)(?m)^\s*projects?\s*$`)},
	{"Certifications", regexp.MustCompile(`(?i)(?m)^\s*(certifications?|licenses?)\s*$`)},
	{"Publications", regexp.MustCompile(`(?i)(?m)^\s*publications?\s*$`)},
	{"Awards", regexp.MustCompile(`(?i)(?m)^\s*(awards|honors|achievements)\s*$`)},
}

// strongActionVerbs is a curated list common in USA-tech resumes.
var strongActionVerbs = map[string]struct{}{}

func init() {
	for _, v := range []string{
		"architected", "built", "led", "shipped", "launched", "delivered", "designed", "developed",
		"implemented", "engineered", "scaled", "migrated", "reduced", "increased", "improved",
		"optimized", "automated", "owned", "drove", "spearheaded", "introduced", "refactored",
		"deployed", "integrated", "mentored", "coached", "established", "founded", "created",
		"prototyped", "researched", "investigated", "resolved", "fixed", "eliminated", "saved",
		"accelerated", "streamlined", "rearchitected", "modernized", "consolidated", "migrated",
		"productionized", "operationalized", "instrumented", "monitored", "secured", "hardened",
	} {
		strongActionVerbs[v] = struct{}{}
	}
}

// Compute runs all heuristics over the extracted document.
func Compute(doc pdf.Document) Signals {
	text := doc.FullText
	lower := strings.ToLower(text)

	bullets := extractBullets(text)
	quantified := 0
	strongVerbs := 0
	for _, b := range bullets {
		bl := strings.ToLower(b)
		if numberRE.MatchString(bl) || percentRE.MatchString(bl) || moneyRE.MatchString(bl) {
			quantified++
		}
		if first := firstWord(bl); first != "" {
			if _, ok := strongActionVerbs[strings.TrimRight(first, ".,;:")]; ok {
				strongVerbs++
			}
		}
	}

	wordCount := len(strings.Fields(text))

	return Signals{
		PageCount:             len(doc.Pages),
		WordCount:             wordCount,
		BulletCount:           len(bullets),
		QuantifiedBulletRatio: ratio(quantified, len(bullets)),
		StrongActionVerbRatio: ratio(strongVerbs, len(bullets)),
		SuspectedMultiColumn:  detectMultiColumn(doc),
		DetectedSections:      detectSections(text),
		PIIFlags:              detectPIIFlags(text, lower),
		HasEmail:              emailRE.MatchString(text),
		HasPhone:              phoneRE.MatchString(text),
		HasLinkedIn:           linkedinRE.MatchString(text),
		HasStreetAddress:      streetRE.MatchString(text),
	}
}

// MatchJD computes simple keyword coverage of a job description against the resume text.
// Keywords are extracted from the JD by removing stopwords and short tokens, then deduped.
func MatchJD(resumeText, jd string) JDAlignment {
	if strings.TrimSpace(jd) == "" {
		return JDAlignment{}
	}
	resumeLower := strings.ToLower(resumeText)

	keywords := extractKeywords(jd)
	matched := make([]string, 0, len(keywords))
	missing := make([]string, 0, len(keywords))
	for _, k := range keywords {
		if strings.Contains(resumeLower, strings.ToLower(k)) {
			matched = append(matched, k)
		} else {
			missing = append(missing, k)
		}
	}

	cov := 0.0
	if len(keywords) > 0 {
		cov = float64(len(matched)) / float64(len(keywords))
	}
	return JDAlignment{
		MatchedKeywords: matched,
		MissingKeywords: missing,
		Coverage:        cov,
	}
}

func extractBullets(text string) []string {
	var bullets []string
	for _, line := range strings.Split(text, "\n") {
		line = strings.TrimRight(line, " \t\r")
		if bulletPrefixRE.MatchString(line) {
			cleaned := bulletPrefixRE.ReplaceAllString(line, "")
			cleaned = strings.TrimSpace(cleaned)
			if cleaned != "" {
				bullets = append(bullets, cleaned)
			}
		}
	}
	return bullets
}

func firstWord(s string) string {
	s = strings.TrimSpace(s)
	for i, ch := range s {
		if ch == ' ' || ch == '\t' {
			return s[:i]
		}
	}
	return s
}

func ratio(num, denom int) float64 {
	if denom == 0 {
		return 0
	}
	return float64(num) / float64(denom)
}

func detectSections(text string) []string {
	found := make([]string, 0, len(sectionPatterns))
	for _, sp := range sectionPatterns {
		if sp.pattern.MatchString(text) {
			found = append(found, sp.name)
		}
	}
	return found
}

func detectPIIFlags(text, lower string) []string {
	var flags []string
	if dobRE.MatchString(text) {
		flags = append(flags, "date_of_birth")
	}
	if maritalRE.MatchString(text) {
		flags = append(flags, "marital_status")
	}
	if nationalityRE.MatchString(text) {
		flags = append(flags, "nationality_or_gender")
	}
	if photoHintRE.MatchString(lower) {
		flags = append(flags, "photo_reference")
	}
	if streetRE.MatchString(text) {
		flags = append(flags, "full_street_address")
	}
	return flags
}

// detectMultiColumn clusters word x-coordinates per page. If two distinct
// clusters dominate, multi-column is suspected. Falls back to a text-pattern
// heuristic when coordinates are unavailable.
func detectMultiColumn(doc pdf.Document) bool {
	for _, p := range doc.Pages {
		if len(p.Words) < 20 {
			continue
		}
		xs := make([]float64, 0, len(p.Words))
		for _, w := range p.Words {
			if w.HasCoords {
				xs = append(xs, w.X)
			}
		}
		if len(xs) < 20 {
			// fall through to text heuristic below
			break
		}
		sort.Float64s(xs)
		min := xs[0]
		max := xs[len(xs)-1]
		if max-min < 100 {
			continue
		}
		mid := (min + max) / 2
		left, right := 0, 0
		for _, x := range xs {
			if x < mid-20 {
				left++
			} else if x > mid+20 {
				right++
			}
		}
		total := left + right
		if total < 20 {
			continue
		}
		// If both halves carry >=30% of words, likely multi-column.
		if float64(left)/float64(total) > 0.3 && float64(right)/float64(total) > 0.3 {
			return true
		}
	}
	// Text fallback: many lines with large internal whitespace gaps.
	gapLines := 0
	totalLines := 0
	for _, line := range strings.Split(doc.FullText, "\n") {
		if strings.TrimSpace(line) == "" {
			continue
		}
		totalLines++
		if strings.Contains(line, "    ") && len(strings.Fields(line)) >= 4 {
			gapLines++
		}
	}
	return totalLines > 30 && float64(gapLines)/float64(totalLines) > 0.4
}

// stopwords used during JD keyword extraction.
var stopwords = map[string]struct{}{}

func init() {
	for _, w := range strings.Fields(`a an and or the of to in for on with at by from as is are be will you we our your their they it this that these those if then than into across about over under more less most least new strong proven excellent good great able ability skills skill experience experiences year years month months work works working role roles position positions responsibilities responsibility requirements requirement required preferred plus nice have has had who what when where why how etc including include includes such us them us their our we i my me you your yourself team teams company companies job jobs role roles candidate candidates`) {
		stopwords[w] = struct{}{}
	}
}

var keywordTokenRE = regexp.MustCompile(`[A-Za-z][A-Za-z0-9\+\#\.\-]{1,}`)

func extractKeywords(jd string) []string {
	tokens := keywordTokenRE.FindAllString(jd, -1)
	seen := make(map[string]struct{}, len(tokens))
	out := make([]string, 0, len(tokens))
	for _, t := range tokens {
		lt := strings.ToLower(t)
		if len(lt) < 2 {
			continue
		}
		if _, isStop := stopwords[lt]; isStop {
			continue
		}
		if _, dup := seen[lt]; dup {
			continue
		}
		seen[lt] = struct{}{}
		// Preserve original casing for display (first occurrence).
		out = append(out, t)
	}
	return out
}
