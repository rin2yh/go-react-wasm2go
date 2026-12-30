//go:build js && wasm

package browser

import "syscall/js"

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
