package pipeline

import (
	"github.com/pdfcpu/pdfcpu/pkg/pdfcpu/model"
	"github.com/pdfcpu/pdfcpu/pkg/pdfcpu/types"
)

// Candidate представляет найденное в XRefTable изображение для обработки.
type Candidate struct {
	ObjNr int
	SD    *types.StreamDict
}

// Run запускает конвейер обработки списка кандидатов.
func Run(
	xRefTable *model.XRefTable,
	candidates []Candidate,
	resolveSMask func(cand Candidate) (*SMaskPair, bool, error),
	cfg EncodeConfig,
	hooks Hooks,
) {
	for _, cand := range candidates {
		pair, hasSMask, err := resolveSMask(cand)
		if err != nil {
			hooks.RecordSkip()
			continue
		}

		if hasSMask {
			ProcessSMaskPair(xRefTable, pair, cfg, hooks)
			continue
		}

		ProcessSingle(xRefTable, cand.ObjNr, cand.SD, cfg, hooks)
	}
}
