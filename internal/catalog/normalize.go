package catalog

import (
	"strings"
	"unicode"

	"golang.org/x/text/unicode/norm"
)

// SearchName lowercases a name, dropping punctuation and Latin accents.
func SearchName(name string) string {
	var b strings.Builder
	pendingSpace, latin := false, false
	for _, r := range norm.NFD.String(name) {
		switch {
		case unicode.Is(unicode.Mn, r):
			// Elsewhere a mark changes the letter: Japanese voicing, Thai vowels.
			if !latin && b.Len() > 0 && !pendingSpace {
				b.WriteRune(r)
			}

		case unicode.IsLetter(r) || unicode.IsDigit(r):
			latin = unicode.Is(unicode.Latin, r)
			if pendingSpace && b.Len() > 0 {
				b.WriteByte(' ')
			}
			pendingSpace = false
			b.WriteRune(unicode.ToLower(r))
		default:
			pendingSpace = true
		}
	}
	return norm.NFC.String(b.String())
}
