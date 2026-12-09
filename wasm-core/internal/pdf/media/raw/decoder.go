package raw

import (
	"errors"
	"fmt"
	"image"

	"github.com/ioncode/inni-tools/internal/pdf/media/pixel"
	"github.com/pdfcpu/pdfcpu/pkg/pdfcpu/types"
)

// ErrTruncatedData возвращается, если длина распакованного потока пикселей меньше ожидаемой.
var ErrTruncatedData = errors.New("raw: truncated pixel data stream")

// DecodeDeps инкапсулирует внешние зависимости для декодирования потока,
// позволяя избежать циклических импортов между пакетами media и raw.
type DecodeDeps struct {
	ResolveColorSpace func(types.Object) (pixel.ColorSpace, error)
	Dereference       func(types.Object) (types.Object, error)
	ConvertCMYK       func([]byte, int, int) (*image.RGBA, error)
}

// DecodeRawImage валидирует заголовок, проверяет достаточность байтов в sd.Content
// и преобразует сырой поток пикселей в стандартный image.Image.
func DecodeRawImage(sd *types.StreamDict, cs pixel.ColorSpace, deps DecodeDeps) (image.Image, error) {
	hdr, err := ParseHeader(sd)
	if err != nil {
		return nil, err
	}

	data := sd.Content
	w, h := hdr.Width, hdr.Height

	switch cs {
	case pixel.SpaceRGB:
		if !pixel.HasEnoughBytes(len(data), w, h, 3) {
			return nil, fmt.Errorf("%w: RGB stream too short for %dx%d", ErrTruncatedData, w, h)
		}
		return pixel.DecodeRGB(data, w, h)

	case pixel.SpaceGray:
		if !pixel.HasEnoughBytes(len(data), w, h, 1) {
			return nil, fmt.Errorf("%w: Gray stream too short for %dx%d", ErrTruncatedData, w, h)
		}
		return pixel.DecodeGray(data, w, h)

	case pixel.SpaceCMYK:
		if !pixel.HasEnoughBytes(len(data), w, h, 4) {
			return nil, fmt.Errorf("%w: CMYK stream too short for %dx%d", ErrTruncatedData, w, h)
		}
		if deps.ConvertCMYK == nil {
			return nil, fmt.Errorf("raw: missing ConvertCMYK dependency")
		}
		return deps.ConvertCMYK(data, w, h)

	case pixel.SpaceIndexed:
		if !pixel.HasEnoughBytes(len(data), w, h, 1) {
			return nil, fmt.Errorf("%w: Indexed stream too short for %dx%d", ErrTruncatedData, w, h)
		}
		if deps.Dereference == nil || deps.ResolveColorSpace == nil {
			return nil, fmt.Errorf("raw: missing dependencies for Indexed ColorSpace")
		}
		palette, err := ParseIndexedPalette(sd.Dict["ColorSpace"], deps.Dereference, deps.ResolveColorSpace, deps.ConvertCMYK)
		if err != nil {
			return nil, err
		}
		return decodeIndexedPixels(data, w, h, palette), nil

	default:
		return nil, fmt.Errorf("raw: unsupported color space %q", cs)
	}
}

// decodeIndexedPixels разворачивает 8-битные индексы пикселей по таблице палитры в image.RGBA.
func decodeIndexedPixels(data []byte, width, height int, palette IndexedPalette) *image.RGBA {
	dst := image.NewRGBA(image.Rect(0, 0, width, height))
	totalPixels := width * height

	for i := 0; i < totalPixels; i++ {
		c := palette.Lookup(data[i])
		off := i * 4
		dst.Pix[off] = c.R
		dst.Pix[off+1] = c.G
		dst.Pix[off+2] = c.B
		dst.Pix[off+3] = c.A
	}

	return dst
}
