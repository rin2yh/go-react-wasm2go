//go:build js && wasm

package main

import (
	"github.com/rin2yh/goreact/browser"
	"github.com/rin2yh/goreact/examples/ssr/web/app"
	"github.com/rin2yh/goreact/react"
)

func main() { browser.Hydrate("root", react.CreateElement(app.Page, react.Props{})) }
