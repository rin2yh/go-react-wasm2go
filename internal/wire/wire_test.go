package wire

import (
	"fmt"
	"testing"
)

func TestRead(t *testing.T) {
	slot := []byte{4, 0, 0, 0, 2, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0xf8, 0x3f}
	if tag, n, x := Read(slot); tag != TagLatin1 || n != 2 || x != 1.5 {
		t.Errorf("got %d %d %v, want 4 2 1.5", tag, n, x)
	}
}

func TestPut(t *testing.T) {
	slot := make([]byte, SlotSize)
	Put(slot, TagUTF16, 3, -2)
	if got, want := fmt.Sprint(slot), "[5 0 0 0 3 0 0 0 0 0 0 0 0 0 0 192]"; got != want {
		t.Errorf("got %s, want %s", got, want)
	}
}

func TestVisit(t *testing.T) {
	var got []int
	Visit([]byte{7, 0, 0, 0, 0xfe, 0xff, 0xff, 0xff}, func(i, n int) { got = append(got, i, n) })
	if fmt.Sprint(got) != "[0 7 1 -2]" {
		t.Errorf("got %v, want [0 7 1 -2]", got)
	}
}

func TestDecodeLatin1(t *testing.T) {
	tests := []struct{ name, give, want string }{
		{"empty", "", ""},
		{"ASCII", "abc", "abc"},
		{"above ASCII", "a\xe9b\xff", "aébÿ"},
		{"only above ASCII", "\x80", "\u0080"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := DecodeLatin1([]byte(tt.give)); got != tt.want {
				t.Errorf("got %q, want %q", got, tt.want)
			}
		})
	}
}

func TestDecodeUTF16(t *testing.T) {
	tests := []struct{ name, give, want string }{
		{"empty", "", ""},
		{"two units", "B0a\x00", "あa"},
		{"a surrogate pair", "\x3d\xd8\x00\xde", "😀"},
		{"a lone surrogate", "\x3d\xd8", "\ufffd"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := DecodeUTF16([]byte(tt.give)); got != tt.want {
				t.Errorf("got %q, want %q", got, tt.want)
			}
		})
	}
}
