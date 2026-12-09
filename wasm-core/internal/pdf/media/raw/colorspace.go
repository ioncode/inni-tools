package raw

import (
	"fmt"

	"github.com/ioncode/inni-tools/internal/pdf/media/pixel"
	"github.com/pdfcpu/pdfcpu/pkg/pdfcpu/model"
	"github.com/pdfcpu/pdfcpu/pkg/pdfcpu/types"
)

// ResolveColorSpace определяет базовое цветовое пространство изображения из словаря StreamDict.
func ResolveColorSpace(xRefTable *model.XRefTable, sd *types.StreamDict) (pixel.ColorSpace, error) {
	if sd == nil {
		return "", ErrMissingColorSpace
	}

	rawCS, exists := sd.Dict["ColorSpace"]
	if !exists || rawCS == nil {
		return "", ErrMissingColorSpace
	}

	return ParseColorSpaceObject(xRefTable, rawCS)
}

// ParseColorSpaceObject рекурсивно разрешает косвенные ссылки и массивы цветовых пространств
// (например, [/ICCBased 12 0 R] или [/Indexed /DeviceRGB 255 <...>]).
func ParseColorSpaceObject(xRefTable *model.XRefTable, obj types.Object) (pixel.ColorSpace, error) {
	resolved, err := xRefTable.Dereference(obj)
	if err != nil {
		return "", fmt.Errorf("%w: failed to dereference ColorSpace: %v", ErrUnsupportedColorSpace, err)
	}

	switch v := resolved.(type) {
	case types.Name:
		return mapDeviceColorSpaceName(v.Value())
	case types.Array:
		return parseColorSpaceArray(xRefTable, v)
	default:
		return "", fmt.Errorf("%w: unexpected ColorSpace object type %T", ErrUnsupportedColorSpace, resolved)
	}
}

// parseColorSpaceArray разбирает составные цветовые пространства в виде PDF-массива.
func parseColorSpaceArray(xRefTable *model.XRefTable, arr types.Array) (pixel.ColorSpace, error) {
	if len(arr) == 0 {
		return "", fmt.Errorf("%w: empty ColorSpace array", ErrUnsupportedColorSpace)
	}

	csName, ok := arr[0].(types.Name)
	if !ok {
		return "", fmt.Errorf("%w: first element of ColorSpace array is not a Name", ErrUnsupportedColorSpace)
	}

	switch csName.Value() {
	case "Indexed":
		if len(arr) < 4 {
			return "", fmt.Errorf("%w: incomplete Indexed ColorSpace array", ErrInvalidIndexed)
		}
		if _, err := ParseColorSpaceObject(xRefTable, arr[1]); err != nil {
			return "", err
		}
		return pixel.SpaceIndexed, nil

	case "ICCBased":
		if len(arr) < 2 {
			return "", fmt.Errorf("%w: missing ICC profile stream reference", ErrUnsupportedColorSpace)
		}
		return resolveICCBased(xRefTable, arr[1])

	default:
		return mapDeviceColorSpaceName(csName.Value())
	}
}

// mapDeviceColorSpaceName сопоставляет стандартные имена Device* с константами пакета pixel.
func mapDeviceColorSpaceName(name string) (pixel.ColorSpace, error) {
	switch name {
	case "DeviceRGB", "RGB":
		return pixel.SpaceRGB, nil
	case "DeviceGray", "G":
		return pixel.SpaceGray, nil
	case "DeviceCMYK", "CMYK":
		return pixel.SpaceCMYK, nil
	default:
		return "", fmt.Errorf("%w: %s", ErrUnsupportedColorSpace, name)
	}
}
