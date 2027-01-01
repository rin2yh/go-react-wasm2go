//go:build js && wasm

package main

import (
	"github.com/rin2yh/goreact/browser"
	"github.com/rin2yh/goreact/examples/shop/app"
	"github.com/rin2yh/goreact/react"
)

func main() {
	browser.Mount("cart", react.CreateElement(app.CartButton, react.Props{}))
	browser.Render("root", react.CreateElement(app.Shop, react.Props{}))
}
