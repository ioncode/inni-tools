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
// список всех растровых XObject Image, исключая объекты, которые являются масками (SMask / Mask).
func findImageCandidates(xRefTable *model.XRefTable, maskRefCounts map[int]int) []imageCandidate {
	var candidates []imageCandidate

	for objNr, entry := range xRefTable.Table {
		if entry == nil || entry.Free || entry.Object == nil {
			continue
		}

		// Пропускаем объекты, которые используются в качестве масок для других изображений.
		if maskRefCounts[objNr] > 0 {
			continue
		}

		sd, ok := extractStreamDict(entry.Object)
		if !ok || !isImageXObject(sd) {
			continue
		}

		candidates = append(candidates, imageCandidate{
			objNr: objNr,
			sd:    sd,
		})
	}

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
