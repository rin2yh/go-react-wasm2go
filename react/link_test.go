package react

import (
	"encoding/binary"
	"fmt"
	"math"
	"slices"
	"strconv"
	"strings"
	"testing"
	"unicode/utf16"
)

// fake は、JSの代わり。渡された値を文字列にして記録し、決めておいた値を返す。
type fake struct { //nolint:mimicmock // 値の並びを組み立てて返すので、生成したモックでは代えられない
	rt      *Runtime
	log     []string
	replies [][]any // 1回の呼び出しに1組。先頭は、例外かどうか
	memory  []byte
}

func newFake() *fake {
	f := &fake{}
	f.rt = NewRuntime(f)
	return f
}

func (f *fake) Enter()                     { f.log = append(f.log, "enter") }
func (f *fake) Leave()                     { f.log = append(f.log, "leave") }
func (f *fake) LetGo(held uint32)          { f.log = append(f.log, fmt.Sprint("letgo ", held)) }
func (f *fake) Send(slots, text []byte)    { f.log = append(f.log, dump(slots, text)) }
func (f *fake) Received() ([]byte, uint32) { return f.memory, 16 }
func (f *fake) Ask() {
	r := []any{false, nil}
	if len(f.replies) > 0 {
		r, f.replies = f.replies[0], f.replies[1:]
	}
	f.receive(r...)
}

// receive は、JSから値が渡された状態にする。
func (f *fake) receive(values ...any) {
	w := &writer{rt: f.rt}
	for _, v := range values {
		w.writeArg(v)
	}
	const start = 16 // 番地を0から始めない
	for s := w.slots; len(s) > 0; s = s[16:] {
		if t := binary.LittleEndian.Uint32(s); t == tagLatin1 || t == tagUTF16 {
			v := math.Float64frombits(binary.LittleEndian.Uint64(s[8:]))
			binary.LittleEndian.PutUint64(s[8:], math.Float64bits(v+start+float64(len(w.slots))))
		}
	}
	f.memory = slices.Concat(make([]byte, start), w.slots, w.text)
	f.memory = f.memory[:len(f.memory):len(f.memory)] // はみ出して読むとpanicになる
}

// took は、これまでの記録を返して消す。
func (f *fake) took() string {
	s := strings.Join(f.log, "\n")
	f.log = nil
	return s
}

// held は、JSの値。
func (f *fake) held(n int64) *Object { return &Object{rt: f.rt, v: n} }

// written は、writeで並べた値を文字列にする。
func (f *fake) written(write func(w *writer)) string {
	w := &writer{rt: f.rt}
	write(w)
	return dump(w.slots, w.text)
}

// dump は、JSに渡す値の並びを読める文字列にする。UTF-16の文字列にはuを付ける。
func dump(slots, text []byte) string {
	var next func() string
	list := func(n int, item func() string) string {
		s := make([]string, n)
		for i := range s {
			s[i] = item()
		}
		return strings.Join(s, " ")
	}
	next = func() string {
		s := slots[:16]
		slots = slots[16:]
		n, v := int(binary.LittleEndian.Uint32(s[4:])), math.Float64frombits(binary.LittleEndian.Uint64(s[8:]))
		tag := binary.LittleEndian.Uint32(s)
		if n != 0 && tag != tagLatin1 && tag != tagUTF16 {
			return fmt.Sprintf("長さが%d", n)
		}
		at := int(v)
		switch tag {
		case tagUndefined:
			return "undefined" + strings.Repeat("!", at)
		case tagNull:
			return "null" + strings.Repeat("!", at)
		case tagBool:
			return map[float64]string{0: "false", 1: "true"}[v]
		case tagNumber:
			return fmt.Sprint(v)
		case tagLatin1:
			return strconv.Quote(string(text[at:][:n]))
		case tagUTF16:
			if at%2 != 0 {
				return "奇数の番地"
			}
			u := make([]uint16, n)
			for i := range u {
				u[i] = binary.LittleEndian.Uint16(text[at+i*2:])
			}
			return "u" + strconv.Quote(string(utf16.Decode(u)))
		case tagArray:
			return "[" + list(at, next) + "]"
		case tagObject:
			return "{" + list(at, func() string { return next() + ":" + next() }) + "}"
		case tagElement:
			return "<" + strings.Repeat("!", at) + list(3, next) + ">"
		case tagHeld:
			return fmt.Sprint("held", at)
		case tagBox:
			return fmt.Sprint("box", at)
		case tagFunc:
			return fmt.Sprint("fn", at)
		case tagError:
			return "error" + strings.Repeat("!", at) + "(" + list(2, next) + ")"
		}
		return fmt.Sprint("種類が", tag)
	}
	var all []string
	for len(slots) > 0 {
		all = append(all, next())
	}
	return strings.Join(all, " ")
}

func want[T comparable](t *testing.T, got, want T) {
	t.Helper()
	if got != want {
		t.Errorf("got  %v\nwant %v", got, want)
	}
}

// panics は、fのpanicの文面が want を含むことを確かめる。
func panics(t *testing.T, want string, f func()) {
	t.Helper()
	defer func() {
		t.Helper()
		if s := fmt.Sprint(recover()); !strings.Contains(s, want) {
			t.Errorf("panicが %q、期待は %q", s, want)
		}
	}()
	f()
}
