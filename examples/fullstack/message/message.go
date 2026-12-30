package message

import (
	"fmt"
	"strings"
	"unicode/utf8"
)

const Path = "/api/messages"

const (
	maxName = 20
	maxText = 200
)

type Message struct {
	ID int `json:"id"`
	Draft
}

type Draft struct {
	Name string `json:"name"`
	Text string `json:"text"`
}

type Problems struct {
	Name string `json:"name,omitempty"`
	Text string `json:"text,omitempty"`
}

func (d Draft) Trim() Draft {
	return Draft{Name: strings.TrimSpace(d.Name), Text: strings.TrimSpace(d.Text)}
}

func (d Draft) Validate() Problems {
	d = d.Trim()
	return Problems{Name: validate("Name", d.Name, maxName), Text: validate("Message", d.Text, maxText)}
}

func validate(label, s string, limit int) string {
	switch n := utf8.RuneCountInString(s); {
	case n == 0:
		return label + " is required"
	case n > limit:
		return fmt.Sprintf("%s can have up to %d characters (now %d)", label, limit, n)
	}
	return ""
}
