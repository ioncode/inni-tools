package raw

import (
	"fmt"

	"github.com/ioncode/inni-tools/internal/pdf/media/pixel"
	"github.com/pdfcpu/pdfcpu/pkg/pdfcpu/model"
	"github.com/pdfcpu/pdfcpu/pkg/pdfcpu/types"
)

// resolveICCBased определяет цветовое пространство ICC-профиля.
// Сначала проверяет необязательное поле /Alternate, а при его отсутствии — количество компонентов /N.
func resolveICCBased(xRefTable *model.XRefTable, profileRef types.Object) (pixel.ColorSpace, error) {
	profileObj, err := xRefTable.Dereference(profileRef)
	if err != nil {
		return "", fmt.Errorf("%w: failed to dereference ICCBased profile: %v", ErrUnsupportedColorSpace, err)
	}

	sd, ok := extractProfileStreamDict(profileObj)
	if !ok {
		return "", fmt.Errorf("%w: ICCBased profile is not a StreamDict", ErrUnsupportedColorSpace)
	}

	if alt, exists := sd.Dict["Alternate"]; exists && alt != nil {
		if cs, err := ParseColorSpaceObject(xRefTable, alt); err == nil {
			return cs, nil
		}
	}

	n := sd.IntEntry("N")
	if n == nil {
		return "", fmt.Errorf("%w: ICCBased profile missing /N entry", ErrUnsupportedColorSpace)
	}

	return mapICCComponentCount(*n)
}

// mapICCComponentCount сопоставляет количество цветовых каналов /N в ICC-профиле
// с базовым цветовым пространством пакета pixel.
func mapICCComponentCount(n int) (pixel.ColorSpace, error) {
	switch n {
	case 1:
		return pixel.SpaceGray, nil
	case 3:
		return pixel.SpaceRGB, nil
	case 4:
		return pixel.SpaceCMYK, nil
	default:
		return "", fmt.Errorf("%w: unsupported ICCBased component count N=%d", ErrUnsupportedColorSpace, n)
	}
}

// extractProfileStreamDict безопасно извлекает *types.StreamDict из разыменованного объекта профиля,
// поддерживая как значение types.StreamDict, так и указатель *types.StreamDict.
func extractProfileStreamDict(obj types.Object) (*types.StreamDict, bool) {
	switch v := obj.(type) {
	case types.StreamDict:
		sdCopy := v
		return &sdCopy, true
	case *types.StreamDict:
		if v == nil {
			return nil, false
		}
		return v, true
	default:
		return nil, false
	}
}
