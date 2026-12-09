package raw

import (
	"errors"
	"fmt"

	"github.com/pdfcpu/pdfcpu/pkg/pdfcpu/types"
)

var (
	// ErrMissingDimensions возвращается, если в словаре изображения отсутствуют /Width или /Height.
	ErrMissingDimensions = errors.New("raw: missing Width or Height")

	// ErrInvalidDimensions возвращается, если ширина или высота <= 0.
	ErrInvalidDimensions = errors.New("raw: non-positive Width or Height")

	// ErrMissingColorSpace возвращается при отсутствии ключа /ColorSpace.
	ErrMissingColorSpace = errors.New("raw: missing ColorSpace")

	// ErrUnsupportedBPC возвращается, если /BitsPerComponent отличается от 8.
	ErrUnsupportedBPC = errors.New("raw: unsupported BitsPerComponent (only 8 is supported)")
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
