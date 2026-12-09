package media

import (
	"github.com/pdfcpu/pdfcpu/pkg/pdfcpu/model"
	"github.com/pdfcpu/pdfcpu/pkg/pdfcpu/types"
)

// extractStreamDict безопасно извлекает *types.StreamDict из объекта XRefTable,
// поддерживая как значение types.StreamDict, так и указатель *types.StreamDict.
func extractStreamDict(obj types.Object) (*types.StreamDict, bool) {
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

// collectMaskRefCounts проходит по XRefTable и подсчитывает, сколько раз каждый объект
// используется как /SMask или /Mask у растровых изображений.
// Это позволяет:
// 1) не обрабатывать маски как самостоятельные изображения;
// 2) безопасно сжимать SMask синхронно с изображением только если у неё ровно один владелец (refCount == 1).
func collectMaskRefCounts(xRefTable *model.XRefTable) map[int]int {
	counts := make(map[int]int)

	for _, entry := range xRefTable.Table {
		if entry == nil || entry.Free || entry.Object == nil {
			continue
		}

		sd, ok := extractStreamDict(entry.Object)
		if !ok || !isImageXObject(sd) {
			continue
		}

		countIndirectRefs(counts, sd.Dict["SMask"])
		countIndirectRefs(counts, sd.Dict["Mask"])
	}

	return counts
}

// countIndirectRefs увеличивает счётчик ссылок для IndirectRef или массива ссылок.
func countIndirectRefs(dst map[int]int, obj types.Object) {
	if obj == nil {
		return
	}

	switch v := obj.(type) {
	case types.IndirectRef:
		dst[v.ObjectNumber.Value()]++
	case *types.IndirectRef:
		if v != nil {
			dst[v.ObjectNumber.Value()]++
		}
	case types.Array:
		for _, item := range v {
			countIndirectRefs(dst, item)
		}
	}
}

// extractSingleIndirectRef извлекает номер объекта, если obj является одиночной косвенной ссылкой.
func extractSingleIndirectRef(obj types.Object) (int, bool) {
	switch v := obj.(type) {
	case types.IndirectRef:
		return v.ObjectNumber.Value(), true
	case *types.IndirectRef:
		if v != nil {
			return v.ObjectNumber.Value(), true
		}
	}
	return 0, false
}

// isUnsupportedMask проверяет случаи прозрачности, которые нельзя пережимать как пару Image+SMask:
// битовые маски (ImageMask: true) или жёсткие цветовые ключи (/Mask).
func isUnsupportedMask(sd *types.StreamDict) bool {
	if sd == nil {
		return false
	}

	if im := sd.BooleanEntry("ImageMask"); im != nil && *im {
		return true
	}

	if v, hasMask := sd.Dict["Mask"]; hasMask && v != nil {
		return true
	}

	return false
}
