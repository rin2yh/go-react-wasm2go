//go:build js && wasm

// conformance は、React本体のテストを1ファイル動かす。conformance/run.py がページごとに起動する。
package main

import (
	"syscall/js"
	"time"

	"github.com/rin2yh/go-react-wasm2go/wasm2go-spa/go/browser"
)

func main() {
	list := js.Global().Get("scripts")
	scripts := make([][]byte, list.Length())
	for i := range scripts {
		b := list.Index(i)
		scripts[i] = make([]byte, b.Length())
		js.CopyBytesToGo(scripts[i], b)
	}
	send := js.Global().Get("send")
	browser.RunConformance(scripts, 280*time.Second, func(kind, data string) { send.Invoke(kind, data) })
}
