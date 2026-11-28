//go:build js && wasm

package main

import (
	"fmt"
	"syscall/js"

	"genericmatch/engine"
)

func main() {
	difference, err := engine.PackPriceDifference(12000, 8000)
	output := js.Global().Get("document").Call("getElementById", "result")
	if err != nil {
		output.Set("textContent", err.Error())
		return
	}
	output.Set("textContent", fmt.Sprintf("Example pack price difference: ₹%d", difference/100))
}
