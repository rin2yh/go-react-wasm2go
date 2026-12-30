//go:build js && wasm

package browser

import (
	"syscall/js"

	"github.com/rin2yh/go-react-wasm2go/internal/engine"
)

func Handles() (boxes, nodes int) { return shared.react.Boxes(), len(shared.ids) }

func Echo(v js.Value) any {
	shared.write(1, v)
	return shared.read(1)
}

func Weakly() int { return shared.weakly }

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

func Report(err error) { apply(func() error { return err }) }

const (
	TagLatin1 = tagLatin1
	TagUTF16  = tagUTF16
	TagBigInt = tagBigInt
	TagObject = tagObject
	TagArray  = tagArray
	TagGuest  = tagGuest
)

func Read(tag, n uint32, b string) any {
	p := engine.Alloc(shared.m, int32(len(b))+1)
	copy(shared.m.Memory[uint32(p):], b)
	shared.put(1, tag, n, float64(uint32(p)))
	return shared.read(1)
}

func Tag(v js.Value) uint32 {
	shared.write(1, v)
	return uint32(shared.slot(1)[0])
}

func Guest(id int) js.Value { return shared.function(id) }
