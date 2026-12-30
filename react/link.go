package react

type Link interface {
	Enter()
	Leave()
	Send(slots, text []byte)
	Ask()
	Received() (memory []byte, slots uint32)
	LetGo(held uint32)
}
