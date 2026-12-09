package media

import (
	"errors"

	"github.com/pdfcpu/pdfcpu/pkg/pdfcpu/model"
)

// Options задаёт параметры оптимизации растровых изображений в PDF-документе.
type Options struct {
	Enabled     bool // Включена ли оптимизация растровых изображений
	MaxDim      int  // Максимальная длина большей стороны изображения в пикселях (0 — не уменьшать)
	JPEGQuality int  // Качество сжатия JPEG от 1 до 100 (по умолчанию 75)
}

// Compress находит в контексте PDF все растровые XObject Image (исключая защищённые маски SMask/Mask),
// декодирует их, при необходимости уменьшает разрешение и пережимает в JPEG.
func Compress(ctx *model.Context, opts Options) Stats {
	var stats Stats

	if !opts.Enabled || ctx == nil || ctx.XRefTable == nil {
		return stats
	}

	xRefTable := ctx.XRefTable

	// Шаг 1: Собираем номера объектов всех масок (SMask / Mask), чтобы не повредить прозрачность.
	protectedMasks := collectMaskObjectNumbers(xRefTable)

	// Шаг 2: Получаем детерминированный список изображений-кандидатов.
	candidates := findImageCandidates(xRefTable, protectedMasks)
	stats.TotalFound = len(candidates)

	encOpts := encodeOptions{
		MaxDim:  opts.MaxDim,
		Quality: opts.JPEGQuality,
	}

	// Шаг 3: Обрабатываем каждое изображение.
	for _, cand := range candidates {
		oldSize := len(cand.sd.Raw)

		// Пропускаем совсем крошечные потоки (менее 1 КБ) — пережатие в JPEG редко уменьшает их размер.
		if oldSize > 0 && oldSize < 1024 {
			stats.recordSkip()
			continue
		}

		img, err := decodeStreamToImage(xRefTable, cand.sd)
		if err != nil {
			// Пропускаем изображения с прозрачностью или инвертированным /Decode без подсчёта как критической ошибки.
			if isSkippableError(err) {
				stats.recordSkip()
				continue
			}
			stats.recordError()
			continue
		}

		jpegData, newW, newH, wasResized, err := transformAndEncodeJPEG(img, encOpts)
		if err != nil {
			stats.recordError()
			continue
		}

		// Заменяем поток только если он стал легче или был уменьшен по разрешению.
		if oldSize > 0 && len(jpegData) >= oldSize && !wasResized {
			stats.recordSkip()
			continue
		}

		replaceWithJPEG(xRefTable, cand.objNr, cand.sd, jpegData, newW, newH)
		stats.recordSuccess(oldSize, len(jpegData), wasResized)
	}

	return stats
}

// isSkippableError определяет ошибки, которые являются штатным пропуском неподдерживаемых
// или защищённых типов изображений, а не сбоем декодирования.
func isSkippableError(err error) bool {
	return errors.Is(err, ErrHasTransparencyMask) ||
		errors.Is(err, ErrInvertedDecodeArray) ||
		errors.Is(err, ErrUnsupportedColorSpace) ||
		errors.Is(err, ErrUnsupportedBitsPerComponent)
}
