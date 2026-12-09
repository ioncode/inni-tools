package decode

import (
	"bytes"
	"fmt"
	"image"
	_ "image/jpeg"

	"github.com/ioncode/inni-tools/internal/pdf/media/raw"
	"github.com/pdfcpu/pdfcpu/pkg/pdfcpu/model"
	"github.com/pdfcpu/pdfcpu/pkg/pdfcpu/types"
)

// decodeStream распаковывает фильтры потока (FlateDecode, ASCII85Decode и т.д.),
// затем пробует декодировать контейнер (JPEG) через стандартный image.Decode,
// а при неудаче разбирает поток как сырой массив пикселей через raw.DecodeRawImage.
func decodeStream(xRefTable *model.XRefTable, sd *types.StreamDict) (image.Image, error) {
	if err := sd.Decode(); err != nil {
		return nil, fmt.Errorf("decode: failed to decode stream filters: %w", err)
	}

	payload := sd.Content
	if len(payload) == 0 {
		payload = sd.Raw
	}

	if len(payload) > 0 {
		if img, _, err := image.Decode(bytes.NewReader(payload)); err == nil {
			return normalizeDecodedImage(img), nil
		}
	}

	img, err := raw.DecodeRawImage(xRefTable, sd, convertCMYKToRGBA)
	if err != nil {
		return nil, err
	}

	return img, nil
}
