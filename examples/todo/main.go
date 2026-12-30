//go:build js && wasm

// todo は、TODO、カウンター、タイマーの3つの画面を持つアプリ。
//
//	go run github.com/rin2yh/go-react-wasm2go/cmd/goreact dev github.com/rin2yh/go-react-wasm2go/examples/todo
package main

import (
	"github.com/rin2yh/go-react-wasm2go/browser"
	"github.com/rin2yh/go-react-wasm2go/examples/todo/app"
	"github.com/rin2yh/go-react-wasm2go/react"
)

func main() { browser.Render("root", react.C0(app.App)) }
