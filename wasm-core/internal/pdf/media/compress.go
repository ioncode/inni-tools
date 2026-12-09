package media

import (
	"errors"

	"github.com/pdfcpu/pdfcpu/pkg/pdfcpu/model"
)

// Options задаёт параметры оптимизации растровых изображений в PDF.
type Options struct {
	Enabled     bool // Включена ли оптимизация
	MaxDim      int  // Максимальная длина стороны в пикселях (0 — без изменений)
	JPEGQuality int  // Качество JPEG (1–100)
}

// Compress выполняет поиск растровых XObject Image в контексте PDF и пережимает их с учетом настроек Options.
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
	candidates := findImageCandidates(xRefTable, maskRefCounts)
	stats.TotalFound = len(candidates)

	encOpts := encodeOptions{
		MaxDim:  opts.MaxDim,
		Quality: opts.JPEGQuality,
	}

	for _, cand := range candidates {
		pair, hasSMask, err := resolveSMaskPair(xRefTable, cand, maskRefCounts)
		if err != nil {
			stats.recordSkip()
			continue
		}
		if hasSMask {
			compressImageWithSMask(xRefTable, pair, encOpts, &stats)
			continue
		}
		compressSingleImage(xRefTable, cand, encOpts, &stats)
	}

	return stats
}

// compressSingleImage обрабатывает одиночное изображение без мягкой маски прозрачности.
func compressSingleImage(
	xRefTable *model.XRefTable,
	cand imageCandidate,
	opts encodeOptions,
	stats *Stats,
) {
	oldSize := len(cand.sd.Raw)

	// Пропускаем совсем крошечные потоки (менее 1 КБ) — пережатие в JPEG редко уменьшает их размер.
	if oldSize > 0 && oldSize < 1024 {
		stats.recordSkip()
		return
	}

	img, err := decodeStreamToImage(xRefTable, cand.sd)
	if err != nil {
		if isSkippableError(err) {
			stats.recordSkip()
			return
		}
		stats.recordError()
		return
	}

	jpegData, newW, newH, wasResized, err := transformAndEncodeJPEG(img, opts)
	if err != nil {
		stats.recordError()
		return
	}

	// Заменяем поток только если он стал легче или был уменьшен по разрешению.
	if oldSize > 0 && len(jpegData) >= oldSize && !wasResized {
		stats.recordSkip()
		return
	}

	replaceWithJPEG(xRefTable, cand.objNr, cand.sd, jpegData, newW, newH, "DeviceRGB")
	stats.recordSuccess(oldSize, len(jpegData), wasResized)
}

// isSkippableError определяет ошибки, которые являются штатным пропуском неподдерживаемых
// или защищённых типов изображений, а не сбоем декодирования.
func isSkippableError(err error) bool {
	return errors.Is(err, ErrHasTransparencyMask) ||
		errors.Is(err, ErrInvertedDecodeArray) ||
		errors.Is(err, ErrUnsupportedColorSpace) ||
		errors.Is(err, ErrUnsupportedBitsPerComponent)
}
