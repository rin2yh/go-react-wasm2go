//go:build js && wasm

// web は、JSXで書いたアプリをブラウザで動かす。
package main

import (
	_ "embed"
	"syscall/js"

	"github.com/rin2yh/go-react-wasm2go/wasm2go-spa/go/browser"
)

//go:embed app.qjsbc
var app []byte

// ページが appBundle を用意していればそれを、なければ埋め込みのアプリを動かす。
func main() {
	if b := js.Global().Get("appBundle"); !b.IsUndefined() {
		app = make([]byte, b.Length())
		js.CopyBytesToGo(app, b)
	}
	browser.RunScript(app)
}
