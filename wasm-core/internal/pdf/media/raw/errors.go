package raw

import "errors"

var (
	// ErrMissingDimensions возвращается, если в словаре изображения отсутствуют /Width или /Height.
	ErrMissingDimensions = errors.New("raw: missing Width or Height")

	// ErrInvalidDimensions возвращается, если ширина или высота <= 0.
	ErrInvalidDimensions = errors.New("raw: non-positive Width or Height")

	// ErrMissingColorSpace возвращается при отсутствии ключа /ColorSpace.
	ErrMissingColorSpace = errors.New("raw: missing ColorSpace")

	// ErrUnsupportedColorSpace возвращается для неизвестных или неподдерживаемых цветовых пространств.
	ErrUnsupportedColorSpace = errors.New("raw: unsupported color space")

	// ErrUnsupportedBPC возвращается, если /BitsPerComponent отличается от 8.
	ErrUnsupportedBPC = errors.New("raw: unsupported BitsPerComponent (only 8 is supported)")

	// ErrInvalidIndexed возвращается при некорректной структуре массива /Indexed.
	ErrInvalidIndexed = errors.New("raw: invalid Indexed ColorSpace definition")

	// ErrInvalidHival возвращается, если максимальный индекс палитры hival выходит за пределы 0..255.
	ErrInvalidHival = errors.New("raw: Indexed hival out of valid range [0..255]")

	// ErrTruncatedData возвращается, если длина распакованного потока пикселей меньше ожидаемой.
	ErrTruncatedData = errors.New("raw: truncated pixel data stream")
)
