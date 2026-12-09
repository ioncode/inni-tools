package media

import (
	"fmt"

	"github.com/ioncode/inni-tools/internal/pdf/media/pixel"
	"github.com/pdfcpu/pdfcpu/pkg/pdfcpu/model"
	"github.com/pdfcpu/pdfcpu/pkg/pdfcpu/types"
)

// resolveColorSpace определяет базовое цветовое пространство изображения из словаря StreamDict.
// Возвращает одно из значений pixel.Space* или ошибку, если пространство отсутствует или не поддерживается.
func resolveColorSpace(xRefTable *model.XRefTable, sd *types.StreamDict) (pixel.ColorSpace, error) {
	if sd == nil {
		return "", ErrInvalidImageHeader
	}

	rawCS, exists := sd.Dict["ColorSpace"]
	if !exists || rawCS == nil {
		return "", fmt.Errorf("%w: missing ColorSpace entry", ErrInvalidImageHeader)
	}

	return parseColorSpaceObject(xRefTable, rawCS)
}

// parseColorSpaceObject рекурсивно разрешает косвенные ссылки и массивы цветовых пространств
// (например, [/ICCBased 12 0 R] или [/Indexed /DeviceRGB 255 <...>]).
func parseColorSpaceObject(xRefTable *model.XRefTable, obj types.Object) (pixel.ColorSpace, error) {
	resolved, err := xRefTable.Dereference(obj)
	if err != nil {
		return "", fmt.Errorf("%w: failed to dereference ColorSpace: %v", ErrUnsupportedColorSpace, err)
	}

	switch v := resolved.(type) {
	case types.Name:
		return mapDeviceColorSpaceName(v.Value())

	case types.Array:
		if len(v) == 0 {
			return "", fmt.Errorf("%w: empty ColorSpace array", ErrUnsupportedColorSpace)
		}

		csName, ok := v[0].(types.Name)
		if !ok {
			return "", fmt.Errorf("%w: first element of ColorSpace array is not a Name", ErrUnsupportedColorSpace)
		}

		switch csName.Value() {
		case "Indexed":
			if len(v) < 4 {
				return "", fmt.Errorf("%w: incomplete Indexed ColorSpace array", ErrInvalidIndexedPalette)
			}
			// Проверяем базовое пространство палитры, чтобы заранее отсеять неподдерживаемые (например, Separation/DeviceN).
			if _, err := parseColorSpaceObject(xRefTable, v[1]); err != nil {
				return "", err
			}
			return pixel.SpaceIndexed, nil

		case "ICCBased":
			if len(v) < 2 {
				return "", fmt.Errorf("%w: missing ICC profile stream reference", ErrUnsupportedColorSpace)
			}
			return resolveICCBasedColorSpace(xRefTable, v[1])

		default:
			return mapDeviceColorSpaceName(csName.Value())
		}

	default:
		return "", fmt.Errorf("%w: unexpected ColorSpace object type %T", ErrUnsupportedColorSpace, resolved)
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

// resolveICCBasedColorSpace определяет цветовое пространство ICC-профиля по количеству компонентов /N
// (или по полю /Alternate, если оно указано).
func resolveICCBasedColorSpace(xRefTable *model.XRefTable, profileRef types.Object) (pixel.ColorSpace, error) {
	profileObj, err := xRefTable.Dereference(profileRef)
	if err != nil {
		return "", fmt.Errorf("%w: failed to dereference ICCBased profile: %v", ErrUnsupportedColorSpace, err)
	}

	sd, ok := profileObj.(types.StreamDict)
	if !ok {
		return "", fmt.Errorf("%w: ICCBased profile is not a StreamDict", ErrUnsupportedColorSpace)
	}

	if alt, exists := sd.Dict["Alternate"]; exists && alt != nil {
		if cs, err := parseColorSpaceObject(xRefTable, alt); err == nil {
			return cs, nil
		}
	}

	n := sd.IntEntry("N")
	if n == nil {
		return "", fmt.Errorf("%w: ICCBased profile missing /N entry", ErrUnsupportedColorSpace)
	}

	switch *n {
	case 1:
		return pixel.SpaceGray, nil
	case 3:
		return pixel.SpaceRGB, nil
	case 4:
		return pixel.SpaceCMYK, nil
	default:
		return "", fmt.Errorf("%w: unsupported ICCBased component count N=%d", ErrUnsupportedColorSpace, *n)
	}
}
