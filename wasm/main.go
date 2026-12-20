//go:build js && wasm

package main

import (
	"encoding/json"
	"math"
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
	search := js.FuncOf(func(_ js.Value, args []js.Value) any {
		if len(args) != 2 || args[0].Type() != js.TypeString || args[1].Type() != js.TypeNumber {
			return errorJSON("search expects a query and an integer limit")
		}
		limit := args[1].Float()
		if limit != math.Trunc(limit) || limit < math.MinInt32 || limit > math.MaxInt32 {
			return errorJSON("search limit must be a 32-bit integer")
		}
		if index == nil {
			return errorJSON("load a catalogue index before searching")
		}
		return toJSON(index.Search(args[0].String(), int(limit)))
	})
	prescription := js.FuncOf(func(_ js.Value, args []js.Value) any {
		if len(args) != 1 || args[0].Type() != js.TypeString {
			return errorJSON("prescription expects a JSON array of medicines")
		}
		if index == nil {
			return errorJSON("load a catalogue index before estimating costs")
		}
		var items []catalog.PrescriptionItem
		if err := json.Unmarshal([]byte(args[0].String()), &items); err != nil || items == nil {
			return errorJSON("invalid prescription items")
		}
		estimate, err := index.EstimatePrescription(items)
		if err != nil {
			return errorJSON(err.Error())
		}
		return toJSON(estimate)
	})
	js.Global().Set("genericmatch", map[string]any{"load": load, "match": match, "search": search, "prescription": prescription})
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
