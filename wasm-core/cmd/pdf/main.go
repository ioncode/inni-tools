//go:build js && wasm

package main

import (
	"bytes"
	"context"
	"runtime"
	"runtime/debug"
	"strings"
	"syscall/js"

	"github.com/pdfcpu/pdfcpu/pkg/api"
	"github.com/pdfcpu/pdfcpu/pkg/pdfcpu/model"
)

func isAllowedOrigin() bool {
	self := js.Global().Get("self")
	if self.IsUndefined() {
		return false
	}
	location := self.Get("location")
	if location.IsUndefined() {
		return false
	}

	host := strings.ToLower(location.Get("hostname").String())
	return host == "inni.tools" ||
		strings.HasSuffix(host, ".inni.tools") ||
		host == "localhost" ||
		host == "127.0.0.1"
}

func emitProgress(stage string, percent int) {
	cb := js.Global().Get("onInniProgress")
	if cb.Type() == js.TypeFunction {
		cb.Invoke(stage, percent)
	}
}

func configureByMode(mode string) (*model.Configuration, error) {
	conf, err := api.LoadConfiguration(api.ConfigurationOptions{
		Mode: api.ConfigurationModeStateless,
	})
	if err != nil {
		return nil, err
	}

	conf.ValidationMode = model.ValidationRelaxed

	switch mode {
	case "light":
		conf.Optimize = true
		conf.OptimizeResourceDicts = false
		conf.OptimizeDuplicateContentStreams = false
	case "max":
		conf.Optimize = true
		conf.OptimizeResourceDicts = true
		conf.OptimizeDuplicateContentStreams = true
	default:
		conf.Optimize = true
		conf.OptimizeResourceDicts = true
		conf.OptimizeDuplicateContentStreams = false
	}

	return conf, nil
}

func processPDF(this js.Value, args []js.Value) any {
	defer func() {
		runtime.GC()
		debug.FreeOSMemory()
	}()

	if len(args) < 1 {
		return map[string]any{"error": "NO_FILE"}
	}

	jsArray := args[0]
	mode := "balanced"
	if len(args) >= 2 && args[1].Type() == js.TypeString {
		mode = args[1].String()
	}

	emitProgress("reading", 20)
	inBuf := make([]byte, jsArray.Get("length").Int())
	js.CopyBytesToGo(inBuf, jsArray)

	conf, err := configureByMode(mode)
	if err != nil {
		return map[string]any{"error": err.Error()}
	}

	reader := bytes.NewReader(inBuf)
	var outBuf bytes.Buffer

	progressOpts := &api.ProgressOptions{
		Observer: func(ev api.ProgressEvent) error {
			switch ev.Stage {
			case api.ProgressStageReading:
				emitProgress("reading", 30)
			case api.ProgressStageValidating:
				emitProgress("optimizing", 45)
			case api.ProgressStageOptimizing:
				emitProgress("optimizing", 65)
			case api.ProgressStageWriting:
				emitProgress("packing", 80)
			}
			return nil
		},
	}

	if err := api.Optimize(context.Background(), reader, &outBuf, conf, progressOpts); err != nil {
		return map[string]any{"error": err.Error()}
	}

	emitProgress("packing", 90)
	resultBytes := outBuf.Bytes()
	jsOut := js.Global().Get("Uint8Array").New(len(resultBytes))
	js.CopyBytesToJS(jsOut, resultBytes)

	inBuf = nil
	outBuf.Reset()

	emitProgress("done", 100)
	return map[string]any{
		"data":         jsOut,
		"originalSize": jsArray.Get("length").Int(),
		"newSize":      len(resultBytes),
		"mode":         mode,
	}
}

func main() {
	if !isAllowedOrigin() {
		return
	}

	js.Global().Set("inniProcessPDF", js.FuncOf(processPDF))
	select {}
}
