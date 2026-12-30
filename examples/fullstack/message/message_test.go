package message

import (
	"strings"
	"testing"
)

func TestDraft_Trim(t *testing.T) {
	got := Draft{Name: " Gopher\n", Text: "\tこんにちは 。 "}.Trim()
	if want := (Draft{Name: "Gopher", Text: "こんにちは 。"}); got != want {
		t.Errorf("got %+v, want %+v", got, want)
	}
}

func TestDraft_Validate(t *testing.T) {
	tests := []struct {
		name  string
		draft Draft
		want  Problems
	}{
		{name: "exactly at the limit", draft: Draft{Name: strings.Repeat("あ", 20), Text: strings.Repeat("い", 200)}},
		{name: "surrounding spaces are not counted", draft: Draft{Name: " " + strings.Repeat("あ", 20) + " ", Text: "x"}},
		{name: "only spaces", draft: Draft{Name: " ", Text: "\n"}, want: Problems{Name: "Name is required", Text: "Message is required"}},
		{name: "too long", draft: Draft{Name: strings.Repeat("あ", 21), Text: strings.Repeat("い", 201)}, want: Problems{Name: "Name can have up to 20 characters (now 21)", Text: "Message can have up to 200 characters (now 201)"}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := tt.draft.Validate(); got != tt.want {
				t.Errorf("got %+v, want %+v", got, tt.want)
			}
		})
	}
}
