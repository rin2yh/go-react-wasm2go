//go:build js && wasm

package main

import (
	"github.com/rin2yh/goreact/browser"
	"github.com/rin2yh/goreact/examples/playground/web/app"
	"github.com/rin2yh/goreact/react"
)

func main() { browser.Render("root", react.CreateElement(app.Editor, react.Props{})) }
