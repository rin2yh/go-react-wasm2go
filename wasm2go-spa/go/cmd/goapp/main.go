//go:build js && wasm

// goapp は、Goで書いたアプリをブラウザで動かす。
package main

import (
	"github.com/rin2yh/react-go/wasm2go-spa/go/browser"
	"github.com/rin2yh/react-go/wasm2go-spa/go/react"
	"github.com/rin2yh/react-go/wasm2go-spa/go/spa"
	"github.com/rin2yh/react-go/wasm2go-spa/go/todo"
)

func main() {
	browser.Run(func() (*spa.App, *spa.Update, error) { return spa.Render(react.C0(todo.App)) })
}
