package media

import (
	"sort"

	"github.com/pdfcpu/pdfcpu/pkg/pdfcpu/model"
	"github.com/pdfcpu/pdfcpu/pkg/pdfcpu/types"
)

// imageCandidate связывает номер объекта в XRefTable с его потоковым словарём StreamDict.
type imageCandidate struct {
	objNr int
	sd    *types.StreamDict
}

// findImageCandidates сканирует XRefTable и возвращает отсортированный по номеру объекта
// список всех растровых XObject Image, исключая защищённые маски (SMask / Mask).
func findImageCandidates(xRefTable *model.XRefTable, protectedMasks map[int]struct{}) []imageCandidate {
	var candidates []imageCandidate

	for objNr, entry := range xRefTable.Table {
		if entry == nil || entry.Free {
			continue
		}

		// Пропускаем объекты, на которые ссылаются как на маску прозрачности.
		if _, isMask := protectedMasks[objNr]; isMask {
			continue
		}

		sd, ok := entry.Object.(types.StreamDict)
		if !ok {
			continue
		}

		if !isImageXObject(&sd) {
			continue
		}

		// Создаём копию указателя на StreamDict из таблицы, чтобы безопасно модифицировать и сохранять обратно.
		sdCopy := sd
		candidates = append(candidates, imageCandidate{
			objNr: objNr,
			sd:    &sdCopy,
		})
	}

	// Сортируем по objNr для детерминированного порядка обработки и воспроизводимости тестов.
	sort.Slice(candidates, func(i, j int) bool {
		return candidates[i].objNr < candidates[j].objNr
	})

	return candidates
}

// isImageXObject проверяет, что StreamDict является растровым изображением (/Subtype /Image).
func isImageXObject(sd *types.StreamDict) bool {
	if sd == nil {
		return false
	}

	if t := sd.NameEntry("Type"); t != nil && *t != "XObject" {
		return false
	}

	subtype := sd.NameEntry("Subtype")
	return subtype != nil && *subtype == "Image"
}
