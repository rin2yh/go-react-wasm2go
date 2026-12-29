package spa

import "fmt"

// Code はDOM操作の種類。番号は web/dom/loop.js と揃える。
type Code uint8

const (
	Root        Code = iota + 1 // ID, Name=ページにある要素 (root, html, head, body)
	Element                     // ID, Name=タグ, Value=名前空間（HTMLなら空）
	Text                        // ID, Value
	Comment                     // ID, Value
	Data                        // ID, Value
	TextContent                 // ID, Value
	Attr                        // ID, Name, Value
	Unattr                      // ID, Name
	Prop                        // ID, Name, Value
	Flag                        // ID, Name, Arg=0または1
	Style                       // ID, Name, Value
	Insert                      // ID=親, Arg=子, Ref=直後の兄弟（なければ0）
	Remove                      // ID
	Free                        // ID。以後このIDは使われない
	Focus                       // ID
	Log                         // Name=レベル, Value
	BindText                    // ID=親, Arg=ID。親の唯一のテキストノードにArgを割り当てる
)

// 引数の並び。n: Name, v: Value, a: Arg, r: Ref
var layouts = [...]struct{ name, args string }{
	Root: {"root", "n"}, Element: {"element", "nv"}, Text: {"text", "v"}, Comment: {"comment", "v"},
	Data: {"data", "v"}, TextContent: {"textContent", "v"}, Attr: {"attr", "nv"}, Unattr: {"unattr", "n"},
	Prop: {"prop", "nv"}, Flag: {"flag", "na"}, Style: {"style", "nv"}, Insert: {"insert", "ar"},
	Remove: {"remove", ""}, Free: {"free", ""}, Focus: {"focus", ""}, Log: {"log", "nv"}, BindText: {"bindText", "a"},
}

// Op は本物のDOMに反映する1操作。使うフィールドは Code ごとに決まる。
type Op struct {
	Code        Code
	ID          int
	Arg, Ref    int
	Name, Value string
}

func (o Op) String() string {
	l := layouts[o.Code]
	s := fmt.Sprintf("%s %d", l.name, o.ID)
	for _, a := range l.args {
		switch a {
		case 'n':
			s += " " + o.Name
		case 'v':
			s += fmt.Sprintf(" %q", o.Value)
		case 'a':
			s += fmt.Sprintf(" %d", o.Arg)
		case 'r':
			s += fmt.Sprintf(" %d", o.Ref)
		}
	}
	return s
}
