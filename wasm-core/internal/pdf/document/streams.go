package document

import (
	"github.com/ioncode/inni-tools/internal/pdf/stream"
	"github.com/pdfcpu/pdfcpu/pkg/pdfcpu/model"
	"github.com/pdfcpu/pdfcpu/pkg/pdfcpu/types"
)

func recompressAllVectorStreams(ctx *model.Context) (totalSaved int64, errCount int) {
	processed := make(map[int]struct{})

	for objNr, entry := range ctx.XRefTable.Table {
		if entry.Free || entry.Object == nil {
			continue
		}

		if dict, ok := entry.Object.(types.Dict); ok {
			if t := dict.Type(); t != nil && *t == typePage {
				if contentsObj, found := dict.Find(keyContents); found {
					refs, invalid := extractRefs(contentsObj)
					errCount += invalid
					for _, ref := range refs {
						id := ref.ObjectNumber.Value()
						if _, seen := processed[id]; !seen {
							processed[id] = struct{}{}
							saved, err := stream.RecompressFlate(ctx, ref)
							if err != nil {
								errCount++
								continue
							}
							totalSaved += saved
						}
					}
				}
			}
			continue
		}

		ref := *types.NewIndirectRef(objNr, generationOf(entry))
		sd, _, err := ctx.DereferenceStreamDict(ref)
		if err == nil && sd != nil && sd.Subtype() != nil && *sd.Subtype() == subtypeForm {
			if _, seen := processed[objNr]; !seen {
				processed[objNr] = struct{}{}
				saved, err := stream.RecompressFlate(ctx, ref)
				if err != nil {
					errCount++
					continue
				}
				totalSaved += saved
			}
		}
	}

	return totalSaved, errCount
}

func generationOf(entry *model.XRefTableEntry) int {
	if entry != nil && entry.Generation != nil {
		return *entry.Generation
	}
	return 0
}

func extractRefs(obj types.Object) (refs []types.IndirectRef, invalid int) {
	if ref, ok := obj.(types.IndirectRef); ok {
		return []types.IndirectRef{ref}, 0
	}
	if arr, ok := obj.(types.Array); ok {
		refs = make([]types.IndirectRef, 0, len(arr))
		for _, item := range arr {
			if ref, ok := item.(types.IndirectRef); ok {
				refs = append(refs, ref)
			} else {
				invalid++
			}
		}
		return refs, invalid
	}
	return nil, 1
}
