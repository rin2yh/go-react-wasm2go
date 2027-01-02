package main

import "testing"

func Test_langOf(t *testing.T) {
	tests := []struct{ name, version, want string }{
		{"minor version", "1.27", "1.27"},
		{"patch version", "1.27.5", "1.27"},
		{"release candidate", "1.28rc1", "1.28rc1"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := langOf(tt.version); got != tt.want {
				t.Errorf("langOf(%q) = %q, want %q", tt.version, got, tt.want)
			}
		})
	}
}
