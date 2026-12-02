//go:build js && wasm

package wasmbridge

import (
	"errors"
	"syscall/js"
)

const (
	jsTypeUint8Array = "Uint8Array"
	jsPropLength     = "length"
)

var ErrEmptyInput = errors.New("EMPTY_INPUT")

func BytesFromJS(jsArray js.Value) ([]byte, error) {
	if jsArray.IsUndefined() || jsArray.IsNull() {
		return nil, ErrEmptyInput
	}
	length := jsArray.Get(jsPropLength).Int()
	if length <= 0 {
		return nil, ErrEmptyInput
	}
	buf := make([]byte, length)
	js.CopyBytesToGo(buf, jsArray)
	return buf, nil
}

func BytesToJS(data []byte) js.Value {
	jsOut := js.Global().Get(jsTypeUint8Array).New(len(data))
	js.CopyBytesToJS(jsOut, data)
	return jsOut
}
