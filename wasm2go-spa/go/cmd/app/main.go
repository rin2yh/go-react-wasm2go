//go:build js && wasm

// app は、JSXで書いて変換したアプリをブラウザで動かす。
package main

import "github.com/rin2yh/go-react-wasm2go/wasm2go-spa/go/browser"

func main() {
	browser.Run()
}
