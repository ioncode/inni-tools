package decode

import (
	"fmt"
	"image"

	"github.com/ioncode/inni-tools/internal/pdf/media/pixel"
	"github.com/ioncode/inni-tools/internal/pdf/media/raw"
	"github.com/pdfcpu/pdfcpu/pkg/pdfcpu/model"
	"github.com/pdfcpu/pdfcpu/pkg/pdfcpu/types"
)

// DecodeImage проверяет цветовое пространство и декодирует основной поток изображения в image.Image.
func DecodeImage(xRefTable *model.XRefTable, sd *types.StreamDict) (image.Image, error) {
	if _, err := raw.ResolveColorSpace(xRefTable, sd); err != nil {
		return nil, err
	}

	return decodeStream(xRefTable, sd)
}

// DecodeSMask проверяет, что мягкая маска (/SMask) имеет цветовое пространство DeviceGray,
// декодирует её поток и возвращает *image.Gray.
func DecodeSMask(xRefTable *model.XRefTable, sd *types.StreamDict) (*image.Gray, error) {
	if sd == nil {
		return nil, raw.ErrMissingDimensions
	}

	cs, err := raw.ResolveColorSpace(xRefTable, sd)
	if err != nil {
		return nil, err
	}
	if cs != pixel.SpaceGray {
		return nil, fmt.Errorf("%w: SMask must use DeviceGray, got %s", raw.ErrUnsupportedColorSpace, cs)
	}

	img, err := decodeStream(xRefTable, sd)
	if err != nil {
		return nil, err
	}

	return toGray(img), nil
}
