//go:build js && wasm

package wasmbridge

import (
	"runtime"
	"runtime/debug"
	"syscall/js"
)

const (
	jsCallbackProgress = "onInniProgress"
	RespKeyError       = "error"
)

func EmitProgress(stage string, percent int) {
	cb := js.Global().Get(jsCallbackProgress)
	if cb.Type() == js.TypeFunction {
		cb.Invoke(stage, percent)
	}
}

func FreeMemory() {
	runtime.GC()
	debug.FreeOSMemory()
}

func ErrorResponse(err error) map[string]any {
	return map[string]any{RespKeyError: err.Error()}
}
