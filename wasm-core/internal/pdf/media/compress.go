package media

import (
	"errors"
	"fmt"
	"image"

	"github.com/ioncode/inni-tools/internal/pdf/media/pipeline"
	"github.com/pdfcpu/pdfcpu/pkg/pdfcpu/model"
	"github.com/pdfcpu/pdfcpu/pkg/pdfcpu/types"
)

// Options задаёт параметры оптимизации растровых изображений в PDF.
type Options struct {
	Enabled             bool // Включена ли оптимизация
	MaxDim              int  // Максимальная длина стороны в пикселях (0 — без изменений)
	JPEGQuality         int  // Качество JPEG (1–100)
	OptimizeScans       bool // Оптимизация сканов в бинаризированные изображения
	ScanBestCompression bool // Максимальный уровень сжатия Flate для сканов
}

// Compress находит растровые XObject Image в контексте PDF и пережимает их через конвейер pipeline.
func Compress(ctx *model.Context, opts Options) Stats {
	var stats Stats
	if !opts.Enabled || ctx == nil || ctx.XRefTable == nil {
		if ctx == nil || ctx.XRefTable == nil {
			stats.recordError()
		}
		return stats
	}

	xRefTable := ctx.XRefTable
	maskRefCounts := collectMaskRefCounts(xRefTable)
	rawCandidates := findImageCandidates(xRefTable, maskRefCounts)
	stats.TotalFound = len(rawCandidates)

	candidates := make([]pipeline.Candidate, len(rawCandidates))
	for i, c := range rawCandidates {
		fmt.Printf("[MEDIA DEBUG] obj#%d: RawLen=%d Dict=%v\n", c.objNr, len(c.sd.Raw), c.sd.Dict)
		candidates[i] = pipeline.Candidate{ObjNr: c.objNr, SD: c.sd}
	}

	cfg := pipeline.EncodeConfig{
		MaxDim:        opts.MaxDim,
		JPEGQuality:   opts.JPEGQuality,
		OptimizeScans: opts.OptimizeScans,
	}

	hooks := pipeline.Hooks{
		ValidateImage: validateImageStream,
		ValidateSMask: validateDecodeArray,
		IsSkippable:   isSkippableError,
		EncodeJPEG: func(img image.Image, c pipeline.EncodeConfig) ([]byte, int, int, bool, error) {
			return transformAndEncodeJPEG(img, encodeOptions{MaxDim: c.MaxDim, Quality: c.JPEGQuality})
		},
		ReplaceJPEG: replaceWithJPEG,
		EncodeScan: func(img image.Image, maxDim int) ([]byte, int, int, int, types.Object, []byte, bool, bool, error) {
			return transformAndEncodeScan(img, maxDim, opts.ScanBestCompression)
		},
		ReplaceScan:       replaceWithScan,
		ReplaceFlate:      replaceWithFlateGray,
		RecordSuccess:     stats.recordSuccess,
		RecordScanSuccess: stats.recordScanSuccess,
		RecordSkip:        stats.recordSkip,
		RecordError:       stats.recordError,
	}

	pipeline.Run(xRefTable, candidates, func(cand pipeline.Candidate) (*pipeline.SMaskPair, bool, error) {
		return resolveSMaskPair(xRefTable, cand, maskRefCounts)
	}, cfg, hooks)

	for _, c := range rawCandidates {
		fmt.Printf("[MEDIA AFTER] obj#%d: RawLen=%d Dict=%v\n", c.objNr, len(c.sd.Raw), c.sd.Dict)
	}

	return stats
}

func validateImageStream(sd *types.StreamDict) error {
	if isUnsupportedMask(sd) {
		return ErrHasTransparencyMask
	}
	return validateDecodeArray(sd)
}

func isSkippableError(err error) bool {
	return errors.Is(err, ErrHasTransparencyMask) ||
		errors.Is(err, ErrInvertedDecodeArray) ||
		errors.Is(err, ErrUnsupportedColorSpace) ||
		errors.Is(err, ErrUnsupportedBitsPerComponent)
}

func resolveSMaskPair(
	xRefTable *model.XRefTable,
	cand pipeline.Candidate,
	maskRefCounts map[int]int,
) (*pipeline.SMaskPair, bool, error) {
	rawSMask, exists := cand.SD.Dict["SMask"]
	if !exists || rawSMask == nil {
		return nil, false, nil
	}

	smaskObjNr, ok := extractSingleIndirectRef(rawSMask)
	if !ok {
		return nil, true, fmt.Errorf("%w: SMask is not a single IndirectRef", ErrHasTransparencyMask)
	}

	if maskRefCounts[smaskObjNr] != 1 {
		return nil, true, fmt.Errorf("%w: shared SMask object %d", ErrHasTransparencyMask, smaskObjNr)
	}

	entry, ok := xRefTable.Table[smaskObjNr]
	if !ok || entry == nil || entry.Free || entry.Object == nil {
		return nil, true, fmt.Errorf("%w: missing SMask object %d", ErrHasTransparencyMask, smaskObjNr)
	}

	genNr := 0
	if entry.Generation != nil {
		genNr = *entry.Generation
	}

	smaskSD, _, err := xRefTable.DereferenceStreamDict(*types.NewIndirectRef(smaskObjNr, genNr))
	if err != nil || smaskSD == nil || !isImageXObject(smaskSD) {
		return nil, true, fmt.Errorf("%w: SMask object %d is not an Image XObject", ErrHasTransparencyMask, smaskObjNr)
	}

	if isUnsupportedMask(smaskSD) {
		return nil, true, fmt.Errorf("%w: SMask object %d has nested Mask/ImageMask", ErrHasTransparencyMask, smaskObjNr)
	}
	if nested, hasNested := smaskSD.Dict["SMask"]; hasNested && nested != nil {
		return nil, true, fmt.Errorf("%w: nested SMask on object %d", ErrHasTransparencyMask, smaskObjNr)
	}

	return &pipeline.SMaskPair{
		ImgObjNr:   cand.ObjNr,
		ImgSD:      cand.SD,
		SMaskObjNr: smaskObjNr,
		SMaskSD:    smaskSD,
	}, true, nil
}
