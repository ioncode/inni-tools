package media

import (
	"github.com/pdfcpu/pdfcpu/pkg/pdfcpu/model"
	"github.com/pdfcpu/pdfcpu/pkg/pdfcpu/types"
)

// collectMaskObjectNumbers проходит по XRefTable и собирает номера всех объектов,
// на которые ссылаются ключи /SMask или /Mask у растровых изображений.
// Эти объекты необходимо защитить от пережатия, чтобы не сломать прозрачность и размеры масок.
func collectMaskObjectNumbers(xRefTable *model.XRefTable) map[int]struct{} {
	protected := make(map[int]struct{})

	for _, entry := range xRefTable.Table {
		if entry == nil || entry.Free {
			continue
		}

		sd, ok := entry.Object.(types.StreamDict)
		if !ok {
			continue
		}

		if sd.NameEntry("Type") != nil && *sd.NameEntry("Type") != "XObject" {
			continue
		}
		subtype := sd.NameEntry("Subtype")
		if subtype == nil || *subtype != "Image" {
			continue
		}

		addIndirectRef(protected, sd.Dict["SMask"])
		addIndirectRef(protected, sd.Dict["Mask"])
	}

	return protected
}

// addIndirectRef добавляет номер объекта из IndirectRef или массива ссылок в защищённый набор.
func addIndirectRef(dst map[int]struct{}, obj types.Object) {
	if obj == nil {
		return
	}

	switch v := obj.(type) {
	case types.IndirectRef:
		dst[v.ObjectNumber.Value()] = struct{}{}
	case types.Array:
		for _, item := range v {
			if ref, ok := item.(types.IndirectRef); ok {
				dst[ref.ObjectNumber.Value()] = struct{}{}
			}
		}
	}
}

// hasTransparencyMask проверяет, использует ли изображение прозрачность через SMask, Mask
// или само является битовой маской (ImageMask == true).
func hasTransparencyMask(sd *types.StreamDict) bool {
	if sd == nil {
		return false
	}

	if im := sd.BooleanEntry("ImageMask"); im != nil && *im {
		return true
	}

	if _, hasSMask := sd.Dict["SMask"]; hasSMask {
		return true
	}

	if _, hasMask := sd.Dict["Mask"]; hasMask {
		return true
	}

	return false
}
