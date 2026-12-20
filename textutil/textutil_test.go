package textutil

import "testing"

func TestReverse(t *testing.T) {
	for in, want := range map[string]string{"": "", "a": "a", "abc": "cba", "héllo": "olléh"} {
		if got := Reverse(in); got != want {
			t.Errorf("Reverse(%q) = %q, want %q", in, got, want)
		}
	}
}

func TestWordCount(t *testing.T) {
	for in, want := range map[string]int{"": 0, "one": 1, "  two  words ": 2, "a\tb\nc": 3} {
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
