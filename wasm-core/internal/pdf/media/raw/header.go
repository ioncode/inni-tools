package raw

import (
	"fmt"

	"github.com/pdfcpu/pdfcpu/pkg/pdfcpu/types"
)

// ImageHeader содержит проверенные базовые метаданные растрового потока.
type ImageHeader struct {
	Width            int
	Height           int
	BitsPerComponent int
}

// ParseHeader извлекает и валидирует обязательные поля заголовка изображения из StreamDict.
func ParseHeader(sd *types.StreamDict) (ImageHeader, error) {
	if sd == nil {
		return ImageHeader{}, ErrMissingDimensions
	}

	w := sd.IntEntry("Width")
	h := sd.IntEntry("Height")
	if w == nil || h == nil {
		return ImageHeader{}, ErrMissingDimensions
	}

	if *w <= 0 || *h <= 0 {
		return ImageHeader{}, fmt.Errorf("%w: %dx%d", ErrInvalidDimensions, *w, *h)
	}

	if _, hasCS := sd.Dict["ColorSpace"]; !hasCS {
		return ImageHeader{}, ErrMissingColorSpace
	}

	bpc := 8
	if bpcPtr := sd.IntEntry("BitsPerComponent"); bpcPtr != nil {
		bpc = *bpcPtr
	}

	if bpc != 8 {
		return ImageHeader{}, fmt.Errorf("%w: got %d", ErrUnsupportedBPC, bpc)
	}

	return ImageHeader{
		Width:            *w,
		Height:           *h,
		BitsPerComponent: bpc,
	}, nil
}
