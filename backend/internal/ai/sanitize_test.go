package ai

import "testing"

func TestSanitizeUTF8(t *testing.T) {
	cases := []struct {
		name string
		in   string
		want string
	}{
		{"empty", "", ""},
		{"no mojibake", "Plain ASCII text.", "Plain ASCII text."},

		// E2 80 xx — strict cp1252 reversal path.
		{
			name: "em dash (curly-quote variant)",
			in:   "Designed \u00e2\u20ac\u201d built \u00e2\u20ac\u201d shipped.",
			want: "Designed \u2014 built \u2014 shipped.",
		},
		{
			name: "en dash (curly-quote variant)",
			in:   "2020\u00e2\u20ac\u201c2024",
			want: "2020\u20132024",
		},
		{
			name: "right single quote",
			in:   "candidate\u00e2\u20ac\u2122s resume",
			want: "candidate\u2019s resume",
		},
		{
			name: "smart double quotes",
			in:   "\u00e2\u20ac\u0153hello\u00e2\u20ac\u009d world",
			want: "\u201chello\u201d world",
		},
		{
			name: "ellipsis",
			in:   "and so on\u00e2\u20ac\u00a6",
			want: "and so on\u2026",
		},
		{
			name: "bullet",
			in:   "\u00e2\u20ac\u00a2 Item one",
			want: "\u2022 Item one",
		},

		// E2 80 xx — ASCII-normalized fallback path (the user-reported case).
		{
			name: "em dash (straight ASCII quote variant)",
			in:   "Designed \u00e2\u20ac\" built \u00e2\u20ac\" shipped.",
			want: "Designed \u2014 built \u2014 shipped.",
		},
		{
			name: "right apostrophe (straight ASCII quote variant)",
			in:   "candidate\u00e2\u20ac's resume",
			want: "candidate\u2019s resume",
		},
		{
			name: "en dash (straight ASCII hyphen variant)",
			in:   "2020\u00e2\u20ac-2024",
			want: "2020\u20132024",
		},

		// C2 xx — Latin-1 punctuation.
		{
			name: "nbsp",
			in:   "ACME\u00c2\u00a0Corp",
			want: "ACME\u00a0Corp",
		},
		{
			name: "copyright",
			in:   "\u00c2\u00a9 2026",
			want: "\u00a9 2026",
		},

		// C3 xx — Latin-1 letters.
		{
			name: "e-acute",
			in:   "r\u00c3\u00a9sum\u00c3\u00a9",
			want: "r\u00e9sum\u00e9",
		},
		{
			name: "n-tilde",
			in:   "Espa\u00c3\u00b1a",
			want: "Espa\u00f1a",
		},

		// Combined real-world string.
		{
			name: "mixed full sentence",
			in:   "Senior SWE \u00e2\u20ac\" 5 years\u00e2\u20ac\u2122 exp at ACME\u00c2\u00a0Corp, r\u00c3\u00a9sum\u00c3\u00a9 enclosed.",
			want: "Senior SWE \u2014 5 years\u2019 exp at ACME\u00a0Corp, r\u00e9sum\u00e9 enclosed.",
		},

		// Negative case: legitimate "â" not part of mojibake must pass through.
		{
			name: "lone latin a-circumflex preserved",
			in:   "ch\u00e2teau",
			want: "ch\u00e2teau",
		},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			got := SanitizeUTF8(tc.in)
			if got != tc.want {
				t.Errorf("SanitizeUTF8(%q) = %q, want %q", tc.in, got, tc.want)
			}
		})
	}
}
