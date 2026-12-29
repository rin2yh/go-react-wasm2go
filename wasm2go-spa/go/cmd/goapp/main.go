//go:build js && wasm

// goapp は、Goで書いたアプリをブラウザで動かす。URLの末尾が #rows なら、ベンチマークのほうを動かす。
package main

import (
	"syscall/js"

	"github.com/rin2yh/react-go/wasm2go-spa/go/browser"
	"github.com/rin2yh/react-go/wasm2go-spa/go/react"
	"github.com/rin2yh/react-go/wasm2go-spa/go/rows"
	"github.com/rin2yh/react-go/wasm2go-spa/go/todo"
)

func main() {
	app := todo.App
	if js.Global().Get("location").Get("hash").String() == "#rows" {
		app = rows.App
	}
	browser.Render("root", react.C0(app))
}
