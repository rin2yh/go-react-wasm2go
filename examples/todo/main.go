//go:build js && wasm

package main

import (
	"github.com/rin2yh/go-react-wasm2go/browser"
	"github.com/rin2yh/go-react-wasm2go/examples/todo/app"
	"github.com/rin2yh/go-react-wasm2go/react"
)

func main() { browser.Render("root", react.CreateElement(app.App, react.Props{})) }
