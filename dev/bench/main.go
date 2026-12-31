//go:build js && wasm

package main

import (
	"syscall/js"

	"github.com/rin2yh/goreact/browser"
	"github.com/rin2yh/goreact/react"
)

func main() {
	app := App
	if js.Global().Get("location").Get("hash").String() == "#window" {
		app = Window
	}
	browser.Render("root", react.CreateElement(app, react.Props{}))
}
