//go:build js && wasm

package main

import (
	"syscall/js"

	"github.com/ioncode/inni-tools/internal/wasmbridge"
)

const jsFuncProcessPDF = "inniProcessPDF"

func main() {
	if !wasmbridge.IsAllowedOrigin() {
		return
	}

	js.Global().Set(jsFuncProcessPDF, js.FuncOf(handleProcessPDF))
	select {}
}
