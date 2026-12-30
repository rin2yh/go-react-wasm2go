//go:build js && wasm

// conformance は、React本体のテストをブラウザで動かす。
package main

import "github.com/rin2yh/go-react-wasm2go/browser"

func main() {
	browser.RunConformance()
}
