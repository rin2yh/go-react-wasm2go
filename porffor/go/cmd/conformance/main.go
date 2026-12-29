//go:build js && wasm

package main

import "github.com/rin2yh/react-go/porffor/go/browser"

func main() {
	browser.RunConformance()
	select {}
}
