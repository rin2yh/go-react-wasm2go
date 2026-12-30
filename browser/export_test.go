//go:build js && wasm

package browser

import (
	"syscall/js"

	"github.com/rin2yh/go-react-wasm2go/internal/engine"
)

// Handles は、JSに見せているGoの値の数と、JSが使っている要素の数。
func Handles() (boxes, nodes int) { return shared.react.Boxes(), len(shared.ids) }

// Echo は、ブラウザの値を、変換したReactのメモリに書いて読み直す。何かを描画したあとに使う。
func Echo(v js.Value) any {
	shared.write(1, v)
	return shared.read(1)
}

// Weakly は、弱く持っている要素の組の数。
func Weakly() int { return shared.weakly }

// Do は、変換したReactからの頼みを、直接行う。
func Do(op int32, a ...any) js.Value { return shared.do(op, a) }

const (
	OpSet      = opSet
	OpDelete   = opDelete
	OpNew      = opNew
	OpObject   = opObject
	OpArray    = opArray
	OpInstance = opInstance
	OpError    = opError
)

// Report は、エラーをページのエラーとして知らせる。
func Report(err error) { apply(func() error { return err }) }

const (
	TagLatin1 = tagLatin1
	TagUTF16  = tagUTF16
	TagBigInt = tagBigInt
	TagObject = tagObject
	TagArray  = tagArray
	TagGuest  = tagGuest
)

// Read は、変換したReactのメモリに置いた文字列を読む。nは文字の数。
func Read(tag, n uint32, b string) any {
	p := engine.Alloc(shared.m, int32(len(b))+1)
	copy(shared.m.Memory[uint32(p):], b)
	shared.put(1, tag, n, float64(uint32(p)))
	return shared.read(1)
}

// Tag は、ブラウザの値を渡すときの種類。
func Tag(v js.Value) uint32 {
	shared.write(1, v)
	return uint32(shared.slot(1)[0])
}

// Guest は、変換したReactの関数を、ブラウザの関数にしたもの。
func Guest(id int) js.Value { return shared.function(id) }
