package raw

import (
	"fmt"
	"image"

	"github.com/ioncode/inni-tools/internal/pdf/media/pixel"
	"github.com/pdfcpu/pdfcpu/pkg/pdfcpu/model"
	"github.com/pdfcpu/pdfcpu/pkg/pdfcpu/types"
)

// DecodeRawImage валидирует заголовок, определяет цветовое пространство, проверяет достаточность байтов
// в sd.Content и преобразует сырой поток пикселей в стандартный image.Image.
func DecodeRawImage(
	xRefTable *model.XRefTable,
	sd *types.StreamDict,
	convertCMYK func([]byte, int, int) (*image.RGBA, error),
) (image.Image, error) {
	hdr, err := ParseHeader(sd)
	if err != nil {
		return nil, err
	}

	cs, err := ResolveColorSpace(xRefTable, sd)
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
		if convertCMYK == nil {
			return nil, fmt.Errorf("raw: missing ConvertCMYK function")
		}
		return convertCMYK(data, w, h)

	case pixel.SpaceIndexed:
		if !pixel.HasEnoughBytes(len(data), w, h, 1) {
			return nil, fmt.Errorf("%w: Indexed stream too short for %dx%d", ErrTruncatedData, w, h)
		}
		palette, err := ParseIndexedPalette(xRefTable, sd.Dict["ColorSpace"], convertCMYK)
		if err != nil {
			return nil, err
		}
		return decodeIndexedPixels(data, w, h, palette), nil

	default:
		return nil, fmt.Errorf("%w: %q", ErrUnsupportedColorSpace, cs)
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
