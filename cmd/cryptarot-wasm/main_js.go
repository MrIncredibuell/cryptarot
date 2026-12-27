//go:build js && wasm

package main

import (
	"encoding/json"
	"errors"
	"syscall/js"
)

// main registers a global `cryptarot` object with read, lay, spreads and
// pairs functions. Each returns a JSON string; failures are {"error": "..."}.
func main() {
	js.Global().Set("cryptarot", js.ValueOf(map[string]any{
		"read": js.FuncOf(func(_ js.Value, args []js.Value) any {
			if len(args) != 2 {
				return encode(nil, errArgs)
			}
			return encode(read(args[0].String(), args[1].String()))
		}),
		"lay": js.FuncOf(func(_ js.Value, args []js.Value) any {
			if len(args) != 2 {
				return encode(nil, errArgs)
			}
			return encode(lay(args[0].String(), args[1].String()))
		}),
		"spreads": js.FuncOf(func(js.Value, []js.Value) any {
			return encode(spreads(), nil)
		}),
		"pairs": js.FuncOf(func(_ js.Value, args []js.Value) any {
			if len(args) != 1 {
				return encode(nil, errors.New("expected 1 argument"))
			}
			return encode(loadPairs(args[0].String()))
		}),
	}))
	// Tell the page the functions are ready, then keep the program alive.
	js.Global().Call("dispatchEvent", js.Global().Get("Event").New("cryptarot-ready"))
	select {}
}

var errArgs = errors.New("expected 2 arguments")

func encode(v any, err error) any {
	if err != nil {
		v = map[string]string{"error": err.Error()}
	}
	b, err := json.Marshal(v)
	if err != nil {
		b, _ = json.Marshal(map[string]string{"error": err.Error()})
	}
	return string(b)
}
