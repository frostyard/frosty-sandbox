package textutil

import (
	"testing"
	"unicode/utf8"
)

func TestReverse(t *testing.T) {
	for in, want := range map[string]string{"": "", "a": "a", "abc": "cba", "héllo": "olléh",
		"a😀b": "b😀a", "日a本b": "b本a日", "e\u0301x": "x\u0301e"} {
		if got := Reverse(in); got != want {
			t.Errorf("Reverse(%q) = %q, want %q", in, got, want)
		}
	}
}

func TestWordCount(t *testing.T) {
	for in, want := range map[string]int{"": 0, "one": 1, "  two  words ": 2, "a\tb\nc": 3,
		"one\u00a0two":                  2,
		"one\t\u2003\t\u2003two":        2,
		"\u00a0\t\u2003 \u2003\t\u00a0": 0,
	} {
		if got := WordCount(in); got != want {
			t.Errorf("WordCount(%q) = %d, want %d", in, got, want)
		}
	}
}

func TestCapitalize(t *testing.T) {
	tests := []struct{ name, in, want string }{
		{"empty", "", ""},
		{"single", "hello", "Hello"},
		{"multiple", "hello big world", "Hello Big World"},
		{"already", "Hello World", "Hello World"},
		{"mixed case", "hELLO wORLD", "HELLO WORLD"},
		{"whitespace", "  a\tb\n\nc   d  ", "  A\tB\n\nC   D  "},
		{"digit", "123abc 4x", "123abc 4x"},
		{"punct", "-foo \"bar\" .x", "-foo \"bar\" .x"},
		{"accented", "élan über ñandú", "Élan Über Ñandú"},
		{"cyrillic", "привет мир", "Привет Мир"},
		{"greek", "ωραία", "Ωραία"},
		{"non-ascii middle", "aéb xюz", "Aéb Xюz"},
		{"invalid utf8 middle", "a\xff b", "A\xff B"},
		{"invalid utf8 start", "\xffa b", "\xffa B"},
		{"unicode space", "a\u00a0b\u2003c", "A\u00a0B\u2003C"},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			if got := Capitalize(tc.in); got != tc.want {
				t.Errorf("Capitalize(%q) = %q, want %q", tc.in, got, tc.want)
			}
		})
	}
}

func TestTruncate(t *testing.T) {
	tests := []struct {
		name string
		in   string
		n    int
		want string
	}{
		{"empty positive", "", 3, ""},
		{"empty zero", "", 0, ""},
		{"empty negative", "", -1, ""},
		{"zero", "hello", 0, ""},
		{"negative", "hello", -1, ""},
		{"exact ascii", "hello", 5, "hello"},
		{"exact non-ascii", "héllo", 5, "héllo"},
		{"shorter", "hello", 10, "hello"},
		{"longer", "hello world", 5, "hello…"},
		{"accented cut", "héllo wörld", 4, "héll…"},
		{"cut right after multibyte", "héllo", 2, "hé…"},
		{"cjk cut", "日本語テキスト", 3, "日本語…"},
		{"cjk exact bytes exceed n", "日本語", 3, "日本語"},
		{"cjk shorter", "日本語", 5, "日本語"},
		{"emoji cut", "😀😁😂🤣", 2, "😀😁…"},
		{"emoji exact", "😀😁", 2, "😀😁"},
		{"mixed widths", "a é 日 😀 z", 7, "a é 日 😀…"},
		{"n one", "éa", 1, "é…"},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			got := Truncate(tc.in, tc.n)
			if got != tc.want {
				t.Errorf("Truncate(%q, %d) = %q, want %q", tc.in, tc.n, got, tc.want)
			}
			if !utf8.ValidString(got) {
				t.Errorf("Truncate(%q, %d) = %q is not valid UTF-8", tc.in, tc.n, got)
			}
		})
	}
}
