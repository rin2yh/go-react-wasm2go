//go:build js && wasm

package main

import (
	"syscall/js"

	"github.com/rin2yh/goreact/browser"
	"github.com/rin2yh/goreact/react"
	"github.com/rin2yh/goreact/site/app"
)

func main() {
	page := app.PageProps{Slug: app.Home}
	if content := js.Global().Get("document").Call("getElementById", "content"); content.Truthy() {
		page = app.PageProps{Slug: content.Get("dataset").Get("slug").String(), HTML: content.Get("innerHTML").String()}
	}
	browser.Hydrate("root", react.CreateElement(app.Page, page))
}
