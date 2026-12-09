package media

import (
	"errors"
	"fmt"

	"github.com/ioncode/inni-tools/internal/pdf/media/raw"
)

var (
	// ErrInvalidImageHeader возвращается при отсутствии или некорректности обязательных полей (Width, Height, BPC).
	ErrInvalidImageHeader = errors.New("media: invalid image stream header")

	// ErrUnsupportedColorSpace возвращается для неизвестных или неподдерживаемых цветовых пространств.
	ErrUnsupportedColorSpace = errors.New("media: unsupported color space")

	// ErrUnsupportedBitsPerComponent возвращается, если глубина цвета не равна 8 битам.
	ErrUnsupportedBitsPerComponent = errors.New("media: unsupported bits per component")

	// ErrInvalidIndexedPalette возвращается при ошибке разбора палитры /Indexed или некорректном hival.
	ErrInvalidIndexedPalette = errors.New("media: invalid indexed palette")

	// ErrCorruptedPixelData возвращается, если длина распакованного потока меньше ожидаемой.
	ErrCorruptedPixelData = errors.New("media: corrupted or truncated pixel data")

	// ErrInvertedDecodeArray возвращается при нестандартном массиве /Decode (инверсия каналов).
	ErrInvertedDecodeArray = errors.New("media: inverted or unsupported decode array")

	// ErrHasTransparencyMask возвращается, если изображение использует SMask, Mask или является ImageMask.
	ErrHasTransparencyMask = errors.New("media: image uses transparency mask")
)

// wrapImageError переводит низкоуровневые ошибки парсеров raw в типизированные sentinel-ошибки пакета media.
func wrapImageError(err error) error {
	if err == nil {
		return nil
	}

	switch {
	case errors.Is(err, raw.ErrMissingDimensions),
		errors.Is(err, raw.ErrInvalidDimensions),
		errors.Is(err, raw.ErrMissingColorSpace):
		return fmt.Errorf("%w: %v", ErrInvalidImageHeader, err)

	case errors.Is(err, raw.ErrUnsupportedColorSpace):
		return fmt.Errorf("%w: %v", ErrUnsupportedColorSpace, err)

	case errors.Is(err, raw.ErrUnsupportedBPC):
		return fmt.Errorf("%w: %v", ErrUnsupportedBitsPerComponent, err)

	case errors.Is(err, raw.ErrInvalidIndexed),
		errors.Is(err, raw.ErrInvalidHival):
		return fmt.Errorf("%w: %v", ErrInvalidIndexedPalette, err)

	case errors.Is(err, raw.ErrTruncatedData):
		return fmt.Errorf("%w: %v", ErrCorruptedPixelData, err)

	default:
		return err
	}
}
