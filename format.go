package main

import (
	"regexp"
	"strings"
	"unicode"

	"golang.org/x/text/unicode/norm"
)

var (
	camel          = regexp.MustCompile(`([a-z])([A-Z])`)
	spaces         = regexp.MustCompile(`(\s+-\s+|\s+)`)
	quotes         = regexp.MustCompile(`('|")`)
	parentheses    = regexp.MustCompile(`(\(|\)|{|})`)
	other          = regexp.MustCompile(`(,|;|:|<|>|\?|!|@|#|\$|%|\^|\*|\+|=|~)`)
	multidashes    = regexp.MustCompile(`(--+|__+)`)
	trailingDashes = regexp.MustCompile(`(^-|-$)`)
)

// undecomposable maps Latin letters that Unicode does not decompose into a
// base letter plus an accent, so stripLatinAccents leaves them alone.
var undecomposable = strings.NewReplacer(
	"ß", "ss", "ẞ", "SS",
	"æ", "ae", "Æ", "Ae",
	"œ", "oe", "Œ", "Oe",
	"ø", "o", "Ø", "O",
	"ł", "l", "Ł", "L",
	"đ", "d", "Đ", "D",
	"ð", "d", "Ð", "D",
	"þ", "th", "Þ", "Th",
	"ı", "i",
)

// stripLatinAccents removes the accents from Latin letters, whether they are
// stored composed or decomposed, and returns the result in composed form.
//
// Marks on other scripts are kept: there they are part of the spelling, as in
// Cyrillic "й" or Thai tone marks, not an accent that can be dropped.
func stripLatinAccents(s string) string {
	var b strings.Builder
	afterLatin := false
	for _, r := range norm.NFD.String(s) {
		if unicode.Is(unicode.Mn, r) {
			if afterLatin {
				continue
			}
		} else {
			afterLatin = unicode.Is(unicode.Latin, r)
		}
		b.WriteRune(r)
	}
	return norm.NFC.String(b.String())
}

// Format converts s to kebab-case. Accents are removed from Latin letters;
// other scripts are kept as they are.
func Format(s string) string {
	s = strings.ToValidUTF8(s, "")
	s = strings.TrimSpace(s)
	s = quotes.ReplaceAllString(s, "")
	s = stripLatinAccents(s)
	s = undecomposable.Replace(s)
	s = parentheses.ReplaceAllString(s, "-")
	s = other.ReplaceAllString(s, "-")
	s = trailingDashes.ReplaceAllString(s, "")
	s = camel.ReplaceAllString(s, "$1-$2")
	s = spaces.ReplaceAllString(s, "-")
	s = strings.ReplaceAll(s, "_", "-")
	s = strings.ReplaceAll(s, "-.", ".")
	s = strings.ReplaceAll(s, ".-", "-")
	s = strings.ReplaceAll(s, "..", ".")
	s = multidashes.ReplaceAllString(s, "-")
	s = strings.Trim(s, "-")
	s = strings.ToLower(s)

	return s
}
