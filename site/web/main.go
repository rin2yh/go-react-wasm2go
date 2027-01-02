//go:build js && wasm

package main

import (
	"syscall/js"

	"github.com/rin2yh/goreact/browser"
	"github.com/rin2yh/goreact/react"
	"github.com/rin2yh/goreact/site/app"
)

func main() {
	html := ""
	if content := js.Global().Get("document").Call("getElementById", "content"); content.Truthy() {
		html = content.Get("innerHTML").String()
	}
	slug := app.FindSlug(js.Global().Get("location").Get("pathname").String())
	browser.Hydrate("root", react.CreateElement(app.Page, app.PageProps{Slug: slug, HTML: html}))
}
