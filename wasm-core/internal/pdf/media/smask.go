package media

import (
	"bytes"
	"compress/zlib"
	"fmt"
	"image"
	"image/jpeg"

	"github.com/pdfcpu/pdfcpu/pkg/pdfcpu/model"
	"github.com/pdfcpu/pdfcpu/pkg/pdfcpu/types"
	"golang.org/x/image/draw"
)

// smaskPair хранит данные, необходимые для синхронного сжатия основного изображения и его мягкой маски.
type smaskPair struct {
	imgObjNr   int
	imgSD      *types.StreamDict
	smaskObjNr int
	smaskSD    *types.StreamDict
}

// resolveSMaskPair проверяет наличие ключа /SMask у изображения и валидирует возможность
// безопасного синхронного сжатия пары (у маски должен быть ровно один владелец в XRefTable).
func resolveSMaskPair(
	xRefTable *model.XRefTable,
	cand imageCandidate,
	maskRefCounts map[int]int,
) (*smaskPair, bool, error) {
	rawSMask, exists := cand.sd.Dict["SMask"]
	if !exists || rawSMask == nil {
		return nil, false, nil
	}

	smaskObjNr, ok := extractSingleIndirectRef(rawSMask)
	if !ok {
		return nil, true, fmt.Errorf("%w: SMask is not a single IndirectRef", ErrHasTransparencyMask)
	}

	// Если одна и та же SMask используется несколькими изображениями, изменять её размеры небезопасно.
	if maskRefCounts[smaskObjNr] != 1 {
		return nil, true, fmt.Errorf("%w: shared SMask object %d (refs=%d)", ErrHasTransparencyMask, smaskObjNr, maskRefCounts[smaskObjNr])
	}

	entry, ok := xRefTable.Table[smaskObjNr]
	if !ok || entry == nil || entry.Free || entry.Object == nil {
		return nil, true, fmt.Errorf("%w: missing SMask object %d in XRefTable", ErrHasTransparencyMask, smaskObjNr)
	}

	smaskSD, ok := extractStreamDict(entry.Object)
	if !ok || !isImageXObject(smaskSD) {
		return nil, true, fmt.Errorf("%w: SMask object %d is not an Image XObject", ErrHasTransparencyMask, smaskObjNr)
	}

	// Рекурсивные или битовые маски на самой SMask не поддерживаются.
	if isUnsupportedMask(smaskSD) {
		return nil, true, fmt.Errorf("%w: SMask object %d has nested Mask/ImageMask", ErrHasTransparencyMask, smaskObjNr)
	}
	if nested, hasNested := smaskSD.Dict["SMask"]; hasNested && nested != nil {
		return nil, true, fmt.Errorf("%w: nested SMask on object %d", ErrHasTransparencyMask, smaskObjNr)
	}

	return &smaskPair{
		imgObjNr:   cand.objNr,
		imgSD:      cand.sd,
		smaskObjNr: smaskObjNr,
		smaskSD:    smaskSD,
	}, true, nil
}

// compressImageWithSMask синхронно декодирует, масштабирует и сжимает основное изображение и его SMask.
func compressImageWithSMask(
	xRefTable *model.XRefTable,
	pair *smaskPair,
	opts encodeOptions,
	stats *Stats,
) {
	oldImgSize := len(pair.imgSD.Raw)
	oldMaskSize := len(pair.smaskSD.Raw)
	oldTotalSize := oldImgSize + oldMaskSize

	mainImg, err := decodeStreamToImage(xRefTable, pair.imgSD)
	if err != nil {
		if isSkippableError(err) {
			stats.recordSkip()
			return
		}
		stats.recordError()
		return
	}

	maskImg, err := decodeSMaskToGray(xRefTable, pair.smaskSD)
	if err != nil {
		if isSkippableError(err) {
			stats.recordSkip()
			return
		}
		stats.recordError()
		return
	}

	imgBounds := mainImg.Bounds()
	srcW, srcH := imgBounds.Dx(), imgBounds.Dy()
	if srcW <= 0 || srcH <= 0 {
		stats.recordError()
		return
	}

	// Вычисляем целевые габариты по основному изображению и применяем их синхронно к обоим потокам.
	targetW, targetH := computeTargetDimensions(srcW, srcH, opts.MaxDim)
	wasResized := targetW != srcW || targetH != srcH

	jpegData, _, _, _, err := transformAndEncodeJPEG(mainImg, encodeOptions{
		MaxDim:  opts.MaxDim,
		Quality: opts.Quality,
	})
	if err != nil {
		stats.recordError()
		return
	}

	scaledMask := resizeGrayMask(maskImg, targetW, targetH)
	maskData, maskFilter, err := encodeBestGrayMask(scaledMask, opts.Quality)
	if err != nil {
		stats.recordError()
		return
	}

	newTotalSize := len(jpegData) + len(maskData)
	if oldTotalSize > 0 && newTotalSize >= oldTotalSize && !wasResized {
		stats.recordSkip()
		return
	}

	replaceWithJPEG(xRefTable, pair.imgObjNr, pair.imgSD, jpegData, targetW, targetH, "DeviceRGB")

	if maskFilter == "DCTDecode" {
		replaceWithJPEG(xRefTable, pair.smaskObjNr, pair.smaskSD, maskData, targetW, targetH, "DeviceGray")
	} else {
		replaceWithFlateGray(xRefTable, pair.smaskObjNr, pair.smaskSD, maskData, targetW, targetH)
	}

	stats.recordSuccess(oldTotalSize, newTotalSize, wasResized)
}

// resizeGrayMask пропорционально масштабирует маску в оттенках серого до целевых габаритов (dstW, dstH).
func resizeGrayMask(src *image.Gray, dstW, dstH int) *image.Gray {
	bounds := src.Bounds()
	if bounds.Dx() == dstW && bounds.Dy() == dstH {
		return src
	}

	dst := image.NewGray(image.Rect(0, 0, dstW, dstH))
	draw.CatmullRom.Scale(dst, dst.Bounds(), src, bounds, draw.Src, nil)
	return dst
}

// encodeBestGrayMask сжимает маску двумя способами — через FlateDecode (zlib.BestCompression без потерь)
// и через DeviceGray JPEG (с повышенным качеством для сохранения резкости краёв) — и возвращает более лёгкий вариант.
func encodeBestGrayMask(mask *image.Gray, baseQuality int) ([]byte, string, error) {
	flateData, err := compressZlibBest(mask.Pix)
	if err != nil {
		return nil, "", fmt.Errorf("media: zlib encode SMask failed: %w", err)
	}

	maskQuality := baseQuality + 10
	if maskQuality <= 10 {
		maskQuality = 85
	}
	if maskQuality > 95 {
		maskQuality = 95
	}

	var jpegBuf bytes.Buffer
	if err := jpeg.Encode(&jpegBuf, mask, &jpeg.Options{Quality: maskQuality}); err != nil {
		return flateData, "FlateDecode", nil
	}

	jpegData := jpegBuf.Bytes()
	if len(jpegData) < len(flateData) {
		return jpegData, "DCTDecode", nil
	}

	return flateData, "FlateDecode", nil
}

// compressZlibBest сжимает сырые байты пикселей маски с максимальным уровнем zlib.BestCompression.
func compressZlibBest(raw []byte) ([]byte, error) {
	var buf bytes.Buffer
	w, err := zlib.NewWriterLevel(&buf, zlib.BestCompression)
	if err != nil {
		return nil, err
	}
	if _, err := w.Write(raw); err != nil {
		_ = w.Close()
		return nil, err
	}
	if err := w.Close(); err != nil {
		return nil, err
	}
	return buf.Bytes(), nil
}
