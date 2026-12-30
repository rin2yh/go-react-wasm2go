//go:build js && wasm

// bench は、rows.jsx と window.jsx と同じものをGoで書いたベンチマーク。どちらを動かすかは、URLの # のあとで選ぶ。
package main

import (
	"syscall/js"

	"github.com/rin2yh/go-react-wasm2go/browser"
	"github.com/rin2yh/go-react-wasm2go/react"
)

func main() {
	app := App
	if js.Global().Get("location").Get("hash").String() == "#window" {
		app = Window
	}
	browser.Render("root", react.C0(app))
}
