package pipeline

import (
	"bytes"
	"compress/zlib"
	"image"

	"github.com/ioncode/inni-tools/internal/pdf/media/decode"
	"github.com/pdfcpu/pdfcpu/pkg/pdfcpu/model"
	"github.com/pdfcpu/pdfcpu/pkg/pdfcpu/types"
	"golang.org/x/image/draw"
)

// SMaskPair хранит данные для синхронного сжатия основного изображения и его мягкой маски.
type SMaskPair struct {
	ImgObjNr   int
	ImgSD      *types.StreamDict
	SMaskObjNr int
	SMaskSD    *types.StreamDict
}

// ProcessSMaskPair синхронно декодирует, масштабирует и сжимает основное изображение и его SMask.
func ProcessSMaskPair(
	xRefTable *model.XRefTable,
	pair *SMaskPair,
	cfg EncodeConfig,
	hooks Hooks,
) {
	oldImgSize := len(pair.ImgSD.Raw)
	oldMaskSize := len(pair.SMaskSD.Raw)
	oldTotalSize := oldImgSize + oldMaskSize

	if err := hooks.ValidateImage(pair.ImgSD); err != nil {
		if hooks.IsSkippable(err) {
			hooks.RecordSkip()
			return
		}
		hooks.RecordError()
		return
	}

	if err := hooks.ValidateSMask(pair.SMaskSD); err != nil {
		if hooks.IsSkippable(err) {
			hooks.RecordSkip()
			return
		}
		hooks.RecordError()
		return
	}

	mainImg, err := decode.DecodeImage(xRefTable, pair.ImgSD)
	if err != nil {
		if hooks.IsSkippable(err) {
			hooks.RecordSkip()
			return
		}
		hooks.RecordError()
		return
	}

	maskImg, err := decode.DecodeSMask(xRefTable, pair.SMaskSD)
	if err != nil {
		if hooks.IsSkippable(err) {
			hooks.RecordSkip()
			return
		}
		hooks.RecordError()
		return
	}

	jpegData, targetW, targetH, wasResized, err := hooks.EncodeJPEG(mainImg, cfg)
	if err != nil {
		hooks.RecordError()
		return
	}

	maskBounds := maskImg.Bounds()
	maskW, maskH := computeMaskBounds(maskBounds.Dx(), maskBounds.Dy(), targetW, targetH, cfg.MaxDim)
	scaledMask := resizeGrayMask(maskImg, maskW, maskH)

	maskData, err := compressZlibBest(scaledMask.Pix)
	if err != nil {
		hooks.RecordError()
		return
	}

	newTotalSize := len(jpegData) + len(maskData)
	if oldTotalSize > 0 && newTotalSize >= oldTotalSize && !wasResized {
		hooks.RecordSkip()
		return
	}

	hooks.ReplaceJPEG(xRefTable, pair.ImgObjNr, pair.ImgSD, jpegData, targetW, targetH, "DeviceRGB")
	hooks.ReplaceFlate(xRefTable, pair.SMaskObjNr, pair.SMaskSD, maskData, maskW, maskH)
	hooks.RecordSuccess(oldTotalSize, newTotalSize, wasResized)
}

func computeMaskBounds(w, h, targetW, targetH, maxDim int) (int, int) {
	if maxDim > 0 && (w > maxDim || h > maxDim) {
		if w >= h {
			h = max(1, int(float64(h)*float64(maxDim)/float64(w)))
			w = maxDim
		} else {
			w = max(1, int(float64(w)*float64(maxDim)/float64(h)))
			h = maxDim
		}
	}
	if w > targetW || h > targetH {
		return targetW, targetH
	}
	return w, h
}

func resizeGrayMask(src *image.Gray, dstW, dstH int) *image.Gray {
	bounds := src.Bounds()
	if bounds.Dx() == dstW && bounds.Dy() == dstH {
		return src
	}
	dst := image.NewGray(image.Rect(0, 0, dstW, dstH))
	draw.CatmullRom.Scale(dst, dst.Bounds(), src, bounds, draw.Src, nil)
	return dst
}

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
