//go:build js && wasm

package browser_test

import (
	"github.com/rin2yh/go-react-wasm2go/browser"
	"github.com/rin2yh/go-react-wasm2go/react"
)

// HTMLの <div id="root"></div> の中に描画する。
func ExampleRender() {
	browser.Render("root", react.H("h1", nil, "Hello"))
}
