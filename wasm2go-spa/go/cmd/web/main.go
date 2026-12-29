//go:build js && wasm

// web は、JSXで書いたアプリをブラウザで動かす。
package main

import (
	"syscall/js"

	"github.com/rin2yh/react-go/wasm2go-spa/go/browser"
	"github.com/rin2yh/react-go/wasm2go-spa/go/spa"
)

// boot は、ページが appBundle を用意していればそれを、なければ埋め込みのアプリを起動する。
func boot() (*spa.App, *spa.Update, error) {
	b := js.Global().Get("appBundle")
	if b.IsUndefined() {
		return spa.Start()
	}
	a, err := spa.New()
	if err != nil {
		return nil, nil, err
	}
	code := make([]byte, b.Length())
	js.CopyBytesToGo(code, b)
	u, err := a.Load(code)
	return a, u, err
}

func main() { browser.Run(boot) }
