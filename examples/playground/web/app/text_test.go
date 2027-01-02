package app

import "testing"

func Test_replaceRange(t *testing.T) {
	tests := []struct {
		name, text string
		start, end int
		want       string
	}{
		{"insert", "ab", 1, 1, "a\tb"},
		{"replace the selection", "abcd", 1, 3, "a\td"},
		{"positions count UTF-16 units", "😀あb", 3, 3, "😀あ\tb"},
		{"past the end", "ab", 5, 9, "ab\t"},
		{"reversed", "ab", 2, 1, "a\tb"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := replaceRange(tt.text, tt.start, tt.end, "\t"); got != tt.want {
				t.Errorf("replaceRange(%q, %d, %d) = %q, want %q", tt.text, tt.start, tt.end, got, tt.want)
			}
		})
	}
}
