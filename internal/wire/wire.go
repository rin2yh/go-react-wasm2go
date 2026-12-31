package wire

import (
	"encoding/binary"
	"math"
	"unicode/utf16"
	"unicode/utf8"
)

const (
	TagUndefined = iota
	TagNull
	TagBool
	TagNumber
	TagLatin1
	TagUTF16
	TagObject
	TagFunction
	TagGuest
	TagThrow
	TagArray
	TagBigInt
)

const (
	OpGet = 1 + iota
	OpSet
	OpHas
	OpDelete
	OpCall
	OpNew
	OpProto
	OpObject
	OpArray
	OpInstance
	OpError
	OpRelease
	OpCopies
	OpTrees
	OpWeaken
	OpFree
	OpGone
	OpGo
)

const (
	Memory   = 224 << 20
	SlotSize = 16
)

func Read(slot []byte) (tag, n uint32, x float64) {
	return binary.LittleEndian.Uint32(slot), binary.LittleEndian.Uint32(slot[4:]), math.Float64frombits(binary.LittleEndian.Uint64(slot[8:]))
}

func Put(slot []byte, tag, n uint32, x float64) {
	binary.LittleEndian.PutUint32(slot, tag)
	binary.LittleEndian.PutUint32(slot[4:], n)
	binary.LittleEndian.PutUint64(slot[8:], math.Float64bits(x))
}

func Visit(b []byte, f func(i, n int)) {
	for i := 0; i < len(b); i += 4 {
		f(i/4, int(int32(binary.LittleEndian.Uint32(b[i:]))))
	}
}

func DecodeLatin1(b []byte) string {
	for i, c := range b {
		if c >= utf8.RuneSelf {
			u := append(make([]byte, 0, len(b)*2), b[:i]...)
			for _, c := range b[i:] {
				u = utf8.AppendRune(u, rune(c))
			}
			return string(u)
		}
	}
	return string(b)
}

func DecodeUTF16(b []byte) string {
	u := make([]uint16, len(b)/2)
	for i := range u {
		u[i] = binary.LittleEndian.Uint16(b[i*2:])
	}
	return string(utf16.Decode(u))
}
