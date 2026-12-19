//go:build js && wasm

package main

import (
	"encoding/json"
	"strings"
	"syscall/js"

	"genericmatch/internal/catalog"
)

func main() {
	var index *catalog.BrowserIndex
	load := js.FuncOf(func(_ js.Value, args []js.Value) any {
		if len(args) != 1 || args[0].Type() != js.TypeString {
			return errorJSON("load expects an index JSON string")
		}
		loaded, err := catalog.LoadIndex(strings.NewReader(args[0].String()))
		if err != nil {
			return errorJSON(err.Error())
		}
		index = loaded
		return `{"ok":true}`
	})
	match := js.FuncOf(func(_ js.Value, args []js.Value) any {
		if len(args) != 1 || args[0].Type() != js.TypeString {
			return errorJSON("match expects a brand name")
		}
		if index == nil {
			return errorJSON("load a catalogue index before matching")
		}
		return toJSON(index.Match(args[0].String()))
	})
	js.Global().Set("genericmatch", map[string]any{"load": load, "match": match})
	select {}
}

func errorJSON(message string) string {
	return toJSON(map[string]string{"error": message})
}

func toJSON(value any) string {
	result, err := json.Marshal(value)
	if err != nil {
		return `{"error":"could not encode result"}`
	}
	return string(result)
}
