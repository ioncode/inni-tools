package document

import (
	"github.com/pdfcpu/pdfcpu/pkg/pdfcpu/model"
	"github.com/pdfcpu/pdfcpu/pkg/pdfcpu/types"
)

func stripPageThumbnails(ctx *model.Context) int {
	count := 0
	for _, entry := range ctx.XRefTable.Table {
		if entry.Free || entry.Object == nil {
			continue
		}
		dict, ok := entry.Object.(types.Dict)
		if !ok {
			continue
		}
		if t := dict.Type(); t != nil && *t == typePage {
			if _, found := dict.Find(keyThumb); found {
				dict.Delete(keyThumb)
				count++
			}
		}
	}
	return count
}

func stripRootMetadata(ctx *model.Context) bool {
	if ctx.RootDict == nil {
		return false
	}
	if _, found := ctx.RootDict.Find(keyMetadata); found {
		ctx.RootDict.Delete(keyMetadata)
		return true
	}
	return false
}

func stripEmbeddedFiles(ctx *model.Context) (removed int, errCount int) {
	if ctx.RootDict == nil {
		return 0, 0
	}

	if namesObj, ok := ctx.RootDict.Find(keyNames); ok {
		namesDict, err := ctx.DereferenceDict(namesObj)
		if err != nil {
			errCount++
		} else if namesDict != nil {
			if _, found := namesDict.Find(keyEmbeddedFiles); found {
				namesDict.Delete(keyEmbeddedFiles)
				removed++
			}
		}
	}
	if _, found := ctx.RootDict.Find(keyAssocFiles); found {
		ctx.RootDict.Delete(keyAssocFiles)
		removed++
	}
	return removed, errCount
}

func stripPrivateData(ctx *model.Context) int {
	removed := 0

	if ctx.RootDict != nil {
		for _, key := range []string{keyPieceInfo, keyStructTreeRoot} {
			if _, found := ctx.RootDict.Find(key); found {
				ctx.RootDict.Delete(key)
				removed++
			}
		}
	}

	for _, entry := range ctx.XRefTable.Table {
		if entry.Free || entry.Object == nil {
			continue
		}
		dict, ok := entry.Object.(types.Dict)
		if !ok {
			continue
		}
		if t := dict.Type(); t != nil && *t == typePage {
			if _, found := dict.Find(keyPieceInfo); found {
				dict.Delete(keyPieceInfo)
				removed++
			}
		}
	}

	return removed
}
