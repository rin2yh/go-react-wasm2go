//go:build js && wasm

// goapp は、Goで書いたアプリをブラウザで動かす。URLの末尾が #rows か #window なら、ベンチマークのほうを動かす。
package main

import (
	"syscall/js"

	"github.com/rin2yh/go-react-wasm2go/wasm2go-spa/go/browser"
	"github.com/rin2yh/go-react-wasm2go/wasm2go-spa/go/react"
	"github.com/rin2yh/go-react-wasm2go/wasm2go-spa/go/rows"
	"github.com/rin2yh/go-react-wasm2go/wasm2go-spa/go/todo"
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
