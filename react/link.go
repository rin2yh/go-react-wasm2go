//nolint:nocomment // doc comments, until go-rinlint can allow them: https://github.com/rin2yh/goreact/issues/70
package react

// Link is for package browser. Apps do not use it.
type Link interface {
	Enter()
	Leave()
	Send(slots, text []byte)
	Ask()
	Received() (memory []byte, slots uint32)
	LetGo(held uint32)
}
