// Package textutil holds small string helpers. It exists to give Frosty
// something real but harmless to change.
package textutil

import (
	"strings"
	"unicode"
	"unicode/utf8"
)

// Reverse returns s with its runes in reverse order.
func Reverse(s string) string {
	r := []rune(s)
	for i, j := 0, len(r)-1; i < j; i, j = i+1, j-1 {
		r[i], r[j] = r[j], r[i]
	}
	return string(r)
}

// WordCount returns the number of whitespace-separated words in s.
func WordCount(s string) int {
	return len(strings.Fields(s))
}

// Capitalize returns s with the first letter of each word upper-cased.
// A word is a run of non-whitespace characters; all whitespace and all other
// characters are preserved exactly. A word starting with a non-letter is
// left unchanged.
func Capitalize(s string) string {
	var b strings.Builder
	b.Grow(len(s))
	start := true
	for i := 0; i < len(s); {
		r, size := utf8.DecodeRuneInString(s[i:])
		invalid := r == utf8.RuneError && size <= 1
		switch {
		case !invalid && unicode.IsSpace(r):
			start = true
		case start:
			start = false
			if !invalid && unicode.IsLetter(r) {
				if u := unicode.ToUpper(r); u != r {
					b.WriteRune(u)
					i += size
					continue
				}
			}
		}
		b.WriteString(s[i : i+size])
		i += size
	}
	return b.String()
}

// Truncate shortens s to at most n runes (Unicode code points, not bytes) and
// marks the cut with an ellipsis. If n <= 0 it returns "". If s has n runes or
// fewer it is returned unchanged. Otherwise the first n runes of s are
// returned followed by "…" (U+2026); the ellipsis is appended and does not
// count toward n. Grapheme clusters are not considered: the unit is the rune.
func Truncate(s string, n int) string {
	if n <= 0 {
		return ""
	}
	count := 0
	for i := range s {
		if count == n {
			return s[:i] + "…"
		}
		count++
	}
	return s
}
