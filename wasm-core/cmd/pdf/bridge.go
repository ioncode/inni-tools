//go:build js && wasm

package main

import (
	"context"
	"syscall/js"

	"github.com/ioncode/inni-tools/internal/wasmbridge"
)

const (
	respKeyData         = "data"
	respKeyOriginalSize = "originalSize"
	respKeyNewSize      = "newSize"
	respKeyMode         = "mode"
	respKeyStats        = "stats"
)

func handleProcessPDF(this js.Value, args []js.Value) any {
	defer wasmbridge.FreeMemory()

	if len(args) < 1 {
		return wasmbridge.ErrorResponse(ErrNoFile)
	}

	mode := ModeBalanced
	if len(args) >= 2 && args[1].Type() == js.TypeString {
		mode = args[1].String()
	}

	wasmbridge.EmitProgress(StageReading, 20)

	inBuf, err := wasmbridge.BytesFromJS(args[0])
	if err != nil {
		return wasmbridge.ErrorResponse(err)
	}
	origSize := len(inBuf)

	resultBytes, report, err := compressPDF(context.Background(), inBuf, mode, wasmbridge.EmitProgress)
	inBuf = nil
	if err != nil {
		return wasmbridge.ErrorResponse(err)
	}

	wasmbridge.EmitProgress(StagePacking, 95)
	jsOut := wasmbridge.BytesToJS(resultBytes)

	newSize := len(resultBytes)
	savedTotal := max(0, origSize-newSize)
	savedPercent := 0.0
	if origSize > 0 {
		savedPercent = float64(savedTotal) / float64(origSize) * 100.0
	}

	wasmbridge.EmitProgress(StageDone, 100)

	return map[string]any{
		respKeyData:         jsOut,
		respKeyOriginalSize: origSize,
		respKeyNewSize:      newSize,
		respKeyMode:         mode,
		respKeyStats:        buildStatsMap(report, savedTotal, savedPercent),
	}
}

func buildStatsMap(report CompressionReport, savedTotal int, savedPercent float64) map[string]any {
	return map[string]any{
		"pages":        report.Pages,
		"totalErrors":  report.TotalErrors,
		"savedBytes":   savedTotal,
		"savedPercent": savedPercent,
		"images": map[string]any{
			"found":          report.Media.TotalFound,
			"compressed":     report.Media.Compressed,
			"resized":        report.Media.Resized,
			"scansOptimized": report.Media.ScansOptimized,
			"savedBytes":     report.Media.SavedBytes,
			"errors":         report.Media.Errors,
		},
		"fonts": map[string]any{
			"optimized":  report.Fonts.OptimizedCount,
			"savedBytes": report.Fonts.SavedBytes,
			"errors":     report.Fonts.Errors,
		},
		"document": map[string]any{
			"thumbnailsRemoved":  report.Document.ThumbnailsRemoved,
			"metadataRemoved":    report.Document.MetadataRemoved,
			"attachmentsRemoved": report.Document.AttachmentsRemoved,
			"privateDataRemoved": report.Document.PrivateDataRemoved,
			"streamsSavedBytes":  report.Document.StreamsSavedBytes,
			"errors":             report.Document.Errors,
		},
	}
}
