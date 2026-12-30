//go:build js && wasm

package browser

// Handles は、JSに見せているGoの値の数と、JSが使っている要素の数。
func Handles() (boxes, nodes int) { return shared.react.Boxes(), len(shared.ids) }
