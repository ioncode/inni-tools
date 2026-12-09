package raw

import (
	"errors"
	"fmt"
	"image"
	"image/color"

	"github.com/ioncode/inni-tools/internal/pdf/media/pixel"
	"github.com/pdfcpu/pdfcpu/pkg/pdfcpu/types"
)

var (
	// ErrInvalidIndexed возвращается при некорректной структуре массива /Indexed.
	ErrInvalidIndexed = errors.New("raw: invalid Indexed ColorSpace definition")

	// ErrInvalidHival возвращается, если максимальный индекс палитры hival выходит за пределы 0..255.
	ErrInvalidHival = errors.New("raw: Indexed hival out of valid range [0..255]")
)

// IndexedPalette хранит декодированную палитру цветов в формате RGBA.
type IndexedPalette struct {
	Colors []color.RGBA
}

// Lookup возвращает цвет из палитры по индексу пикселя.
// Если индекс превышает hival (выходит за пределы палитры), возвращается прозрачный чёрный цвет.
func (p IndexedPalette) Lookup(idx byte) color.RGBA {
	if int(idx) < len(p.Colors) {
		return p.Colors[idx]
	}
	return color.RGBA{A: 255}
}

// ParseIndexedPalette разбирает массив [/Indexed base hival lookup], валидирует hival (0..255)
// и декодирует таблицу цветов в слайс color.RGBA.
func ParseIndexedPalette(
	rawCS types.Object,
	deref func(types.Object) (types.Object, error),
	resolveBaseCS func(types.Object) (pixel.ColorSpace, error),
	convertCMYK func([]byte, int, int) (*image.RGBA, error),
) (IndexedPalette, error) {
	resolvedCS, err := deref(rawCS)
	if err != nil {
		return IndexedPalette{}, fmt.Errorf("%w: failed to dereference ColorSpace: %v", ErrInvalidIndexed, err)
	}

	arr, ok := resolvedCS.(types.Array)
	if !ok || len(arr) < 4 {
		return IndexedPalette{}, fmt.Errorf("%w: expected array of at least 4 elements", ErrInvalidIndexed)
	}

	baseSpace, err := resolveBaseCS(arr[1])
	if err != nil {
		return IndexedPalette{}, fmt.Errorf("%w: invalid base color space: %v", ErrInvalidIndexed, err)
	}

	hivalObj, err := deref(arr[2])
	if err != nil {
		return IndexedPalette{}, fmt.Errorf("%w: failed to dereference hival: %v", ErrInvalidIndexed, err)
	}

	hivalInt, ok := hivalObj.(types.Integer)
	if !ok {
		return IndexedPalette{}, fmt.Errorf("%w: hival is not an integer", ErrInvalidIndexed)
	}

	hival := hivalInt.Value()
	if hival < 0 || hival > 255 {
		return IndexedPalette{}, fmt.Errorf("%w: got %d", ErrInvalidHival, hival)
	}

	entryCount := hival + 1
	lookupBytes, err := extractLookupBytes(arr[3], deref)
	if err != nil {
		return IndexedPalette{}, err
	}

	colors, err := buildPaletteColors(baseSpace, entryCount, lookupBytes, convertCMYK)
	if err != nil {
		return IndexedPalette{}, err
	}

	return IndexedPalette{Colors: colors}, nil
}

// extractLookupBytes извлекает сырые байты таблицы цветов из StreamDict или StringLiteral / HexLiteral.
func extractLookupBytes(
	lookupObj types.Object,
	deref func(types.Object) (types.Object, error),
) ([]byte, error) {
	resolved, err := deref(lookupObj)
	if err != nil {
		return nil, fmt.Errorf("%w: failed to dereference lookup table: %v", ErrInvalidIndexed, err)
	}

	switch v := resolved.(type) {
	case types.StreamDict:
		if err := v.Decode(); err != nil {
			return nil, fmt.Errorf("%w: failed to decode lookup stream: %v", ErrInvalidIndexed, err)
		}
		return v.Content, nil

	case types.StringLiteral:
		return types.Unescape(v.Value())

	case types.HexLiteral:
		return v.Bytes()

	default:
		return nil, fmt.Errorf("%w: unsupported lookup object type %T", ErrInvalidIndexed, resolved)
	}
}

// buildPaletteColors преобразует байты таблицы палитры в массив color.RGBA в зависимости от базового пространства.
func buildPaletteColors(
	baseSpace pixel.ColorSpace,
	entryCount int,
	data []byte,
	convertCMYK func([]byte, int, int) (*image.RGBA, error),
) ([]color.RGBA, error) {
	colors := make([]color.RGBA, entryCount)

	switch baseSpace {
	case pixel.SpaceRGB:
		if !pixel.HasEnoughBytes(len(data), entryCount, 1, 3) {
			return nil, fmt.Errorf("%w: truncated RGB palette data (need %d, got %d)", ErrTruncatedData, entryCount*3, len(data))
		}
		for i := 0; i < entryCount; i++ {
			off := i * 3
			colors[i] = color.RGBA{R: data[off], G: data[off+1], B: data[off+2], A: 255}
		}

	case pixel.SpaceGray:
		if !pixel.HasEnoughBytes(len(data), entryCount, 1, 1) {
			return nil, fmt.Errorf("%w: truncated Gray palette data (need %d, got %d)", ErrTruncatedData, entryCount, len(data))
		}
		for i := 0; i < entryCount; i++ {
			g := data[i]
			colors[i] = color.RGBA{R: g, G: g, B: g, A: 255}
		}

	case pixel.SpaceCMYK:
		if !pixel.HasEnoughBytes(len(data), entryCount, 1, 4) {
			return nil, fmt.Errorf("%w: truncated CMYK palette data (need %d, got %d)", ErrTruncatedData, entryCount*4, len(data))
		}
		rgbaImg, err := convertCMYK(data[:entryCount*4], entryCount, 1)
		if err != nil {
			return nil, err
		}
		for i := 0; i < entryCount; i++ {
			off := i * 4
			colors[i] = color.RGBA{
				R: rgbaImg.Pix[off],
				G: rgbaImg.Pix[off+1],
				B: rgbaImg.Pix[off+2],
				A: 255,
			}
		}

	default:
		return nil, fmt.Errorf("%w: unsupported palette base space %s", ErrInvalidIndexed, baseSpace)
	}

	return colors, nil
}
