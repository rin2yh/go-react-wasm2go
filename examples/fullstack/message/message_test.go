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
		{name: "上限ちょうど", draft: Draft{Name: strings.Repeat("あ", 20), Text: strings.Repeat("い", 200)}},
		{name: "前後の空白は数えない", draft: Draft{Name: " " + strings.Repeat("あ", 20) + " ", Text: "x"}},
		{name: "空白だけ", draft: Draft{Name: " ", Text: "\n"}, want: Problems{Name: "名前を入力してください", Text: "本文を入力してください"}},
		{name: "長すぎる", draft: Draft{Name: strings.Repeat("あ", 21), Text: strings.Repeat("い", 201)}, want: Problems{Name: "名前は20文字までです（いま21文字）", Text: "本文は200文字までです（いま201文字）"}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := tt.draft.Validate(); got != tt.want {
				t.Errorf("got %+v, want %+v", got, tt.want)
			}
		})
	}
}
