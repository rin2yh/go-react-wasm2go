//go:build js && wasm

package main

import "github.com/rin2yh/go-react-wasm2go/porffor/go/browser"

func main() {
	browser.RunConformance()
	select {}
}
