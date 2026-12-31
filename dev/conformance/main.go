//go:build js && wasm

package main

import "github.com/rin2yh/goreact/browser"

func main() {
	browser.RunConformance()
}
