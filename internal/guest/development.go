//go:build goreact_dev

package guest

import (
	"github.com/rin2yh/go-react-wasm2go/internal/enginedev"
	"github.com/rin2yh/go-react-wasm2go/internal/enginedev/base"
)

type (
	Module     = base.Module
	WASIConfig = base.WASIConfig
)

var (
	New        = engine.NewWithWASIReserve
	NewWASI    = base.NewWASI
	Initialize = engine.Initialize
	Init       = engine.Init
	Buf        = engine.Buf
	Alloc      = engine.Alloc
	Call       = engine.Call
	Drop       = engine.Drop
	Enter      = engine.Enter
	Leave      = engine.Leave
	Ask        = engine.Ask
	Send       = engine.Send
	Out        = engine.Out
	LetGo      = engine.Letgo
)
