package codec

import (
	"bytes"
	"compress/zlib"
	"fmt"
	"image"

	"github.com/ioncode/inni-tools/internal/pdf/media/scan"
)

const (
	// BitsPerComponent2Bit задаёт битность компонента для 2-битного индексированного потока.
	BitsPerComponent2Bit = 2
)

// EncodeResult содержит готовый для записи в PDF поток Flate-данных и метаданные.
type EncodeResult struct {
	Data             []byte
	Width            int
	Height           int
	BitsPerComponent int
	Palette          []byte
}

// Encode выполняет 2-битную палитризацию изображения и сжимает поток в zlib (FlateDecode).
func Encode(img image.Image, analysis scan.Analysis, bestCompression bool) (EncodeResult, error) {
	if img == nil || !analysis.IsScan {
		return EncodeResult{}, fmt.Errorf("codec: invalid image or non-scan analysis")
	}

	bounds := img.Bounds()
	w, h := bounds.Dx(), bounds.Dy()

	raw, palette := packTwoBitIndexed(img, analysis.Threshold, analysis.AccentRGB, analysis.HasAccent)

	level := zlibCompressionLevel
	if bestCompression {
		level = zlib.BestCompression
	}

	var compressed bytes.Buffer
	zw, err := zlib.NewWriterLevel(&compressed, level)
	if err != nil {
		return EncodeResult{}, fmt.Errorf("codec: zlib init failed: %w", err)
	}
	if _, err := zw.Write(raw); err != nil {
		_ = zw.Close()
		return EncodeResult{}, fmt.Errorf("codec: zlib write failed: %w", err)
	}
	if err := zw.Close(); err != nil {
		return EncodeResult{}, fmt.Errorf("codec: zlib close failed: %w", err)
	}

	return EncodeResult{
		Data:             compressed.Bytes(),
		Width:            w,
		Height:           h,
		BitsPerComponent: BitsPerComponent2Bit,
		Palette:          palette,
	}, nil
}
