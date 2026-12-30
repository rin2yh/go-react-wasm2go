//go:build js && wasm

// goapp は、Goで書いたアプリをブラウザで動かす。URLの末尾が #rows か #window なら、ベンチマークのほうを動かす。
package main

import (
	"syscall/js"

	"github.com/rin2yh/go-react-wasm2go/browser"
	"github.com/rin2yh/go-react-wasm2go/internal/rows"
	"github.com/rin2yh/go-react-wasm2go/internal/todo"
	"github.com/rin2yh/go-react-wasm2go/react"
)

func main() {
	app := todo.App
	switch js.Global().Get("location").Get("hash").String() {
	case "#rows":
		app = rows.App
	case "#window":
		app = rows.Window
	}
	browser.Render("root", react.C0(app))
}
