package pipeline

import (
	"image"

	"github.com/ioncode/inni-tools/internal/pdf/media/decode"
	"github.com/pdfcpu/pdfcpu/pkg/pdfcpu/model"
	"github.com/pdfcpu/pdfcpu/pkg/pdfcpu/types"
)

// EncodeConfig задаёт параметры масштабирования и сжатия для конвейера.
type EncodeConfig struct {
	MaxDim      int
	JPEGQuality int
}

// Hooks связывает конвейер с утилитами валидации, трансформации и записи в XRefTable.
type Hooks struct {
	ValidateImage func(sd *types.StreamDict) error
	ValidateSMask func(sd *types.StreamDict) error
	IsSkippable   func(err error) bool
	EncodeJPEG    func(img image.Image, cfg EncodeConfig) (data []byte, w, h int, resized bool, err error)
	ReplaceJPEG   func(xRefTable *model.XRefTable, objNr int, sd *types.StreamDict, data []byte, w, h int, cs string)
	ReplaceFlate  func(xRefTable *model.XRefTable, objNr int, sd *types.StreamDict, data []byte, w, h int)
	RecordSuccess func(oldSize, newSize int, resized bool)
	RecordSkip    func()
	RecordError   func()
}

// ProcessSingle обрабатывает одиночное растровое изображение без мягкой маски прозрачности.
func ProcessSingle(
	xRefTable *model.XRefTable,
	objNr int,
	sd *types.StreamDict,
	cfg EncodeConfig,
	hooks Hooks,
) {
	oldSize := len(sd.Raw)
	if oldSize > 0 && oldSize < 1024 {
		hooks.RecordSkip()
		return
	}

	if err := hooks.ValidateImage(sd); err != nil {
		if hooks.IsSkippable(err) {
			hooks.RecordSkip()
			return
		}
		hooks.RecordError()
		return
	}

	img, err := decode.DecodeImage(xRefTable, sd)
	if err != nil {
		if hooks.IsSkippable(err) {
			hooks.RecordSkip()
			return
		}
		hooks.RecordError()
		return
	}

	jpegData, newW, newH, wasResized, err := hooks.EncodeJPEG(img, cfg)
	if err != nil {
		hooks.RecordError()
		return
	}

	if oldSize > 0 && len(jpegData) >= oldSize && !wasResized {
		hooks.RecordSkip()
		return
	}

	hooks.ReplaceJPEG(xRefTable, objNr, sd, jpegData, newW, newH, "DeviceRGB")
	hooks.RecordSuccess(oldSize, len(jpegData), wasResized)
}
