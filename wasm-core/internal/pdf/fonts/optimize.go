package fonts

import (
	"github.com/ioncode/inni-tools/internal/pdf/stream"
	"github.com/pdfcpu/pdfcpu/pkg/pdfcpu/model"
	"github.com/pdfcpu/pdfcpu/pkg/pdfcpu/types"
)

const (
	typeFontDescriptor = "FontDescriptor"

	keyFontFile  = "FontFile"
	keyFontFile2 = "FontFile2"
	keyFontFile3 = "FontFile3"
)

var fontStreamKeys = []string{keyFontFile, keyFontFile2, keyFontFile3}

type Options struct {
	RecompressStreams bool
}

type Stats struct {
	OptimizedCount int
	SavedBytes     int64
	Errors         int
}

func Optimize(ctx *model.Context, opts Options) Stats {
	var stats Stats
	if !opts.RecompressStreams {
		return stats
	}
	if ctx == nil {
		stats.Errors++
		return stats
	}

	processed := make(map[int]struct{})

	for _, entry := range ctx.XRefTable.Table {
		if entry.Free || entry.Object == nil {
			continue
		}
		dict, ok := entry.Object.(types.Dict)
		if !ok {
			continue
		}
		t := dict.Type()
		if t == nil || *t != typeFontDescriptor {
			continue
		}

		for _, key := range fontStreamKeys {
			obj, found := dict.Find(key)
			if !found {
				continue
			}
			ref, ok := obj.(types.IndirectRef)
			if !ok {
				stats.Errors++
				continue
			}
			objNr := ref.ObjectNumber.Value()
			if _, seen := processed[objNr]; seen {
				continue
			}
			processed[objNr] = struct{}{}

			saved, err := stream.RecompressFlate(ctx, ref)
			if err != nil {
				stats.Errors++
				continue
			}
			if saved > 0 {
				stats.OptimizedCount++
				stats.SavedBytes += saved
			}
		}
	}

	return stats
}
