package media

import (
	"bytes"
	"fmt"
	"image"
	_ "image/jpeg" // Регистрация стандартного декодера JPEG для DCTDecode потоков
	"math"

	"github.com/ioncode/inni-tools/internal/pdf/media/pixel"
	"github.com/ioncode/inni-tools/internal/pdf/media/raw"
	"github.com/pdfcpu/pdfcpu/pkg/pdfcpu/model"
	"github.com/pdfcpu/pdfcpu/pkg/pdfcpu/types"
)

// decodeStreamToImage проверяет валидность заголовков/параметров изображения и декодирует поток в image.Image.
func decodeStreamToImage(xRefTable *model.XRefTable, sd *types.StreamDict) (image.Image, error) {
	if hasTransparencyMask(sd) {
		return nil, ErrHasTransparencyMask
	}

	if err := validateDecodeArray(sd); err != nil {
		return nil, err
	}

	cs, err := resolveColorSpace(xRefTable, sd)
	if err != nil {
		return nil, err
	}

	// Если поток уже закодирован как DCTDecode (JPEG), распаковываем его напрямую,
	// предварительно провалидировав заголовок и избежав повторного декодирования фильтров pdfcpu.
	if isDCTEncoded(sd) {
		return decodeDCTStream(sd)
	}

	// Декодируем фильтры потока (FlateDecode, LZWDecode, ASCII85Decode и т.д.).
	if err := sd.Decode(); err != nil {
		return nil, fmt.Errorf("media: failed to decode stream filters: %w", err)
	}

	deps := raw.DecodeDeps{
		ResolveColorSpace: func(obj types.Object) (pixel.ColorSpace, error) {
			return parseColorSpaceObject(xRefTable, obj)
		},
		Dereference: xRefTable.Dereference,
		ConvertCMYK: convertCMYKToRGBA,
	}

	img, err := raw.DecodeRawImage(sd, cs, deps)
	if err != nil {
		return nil, wrapImageError(err)
	}

	return img, nil
}

// isDCTEncoded проверяет, является ли единственный или финальный фильтр потока DCTDecode (JPEG).
func isDCTEncoded(sd *types.StreamDict) bool {
	if sd == nil || len(sd.FilterPipeline) == 0 {
		return false
	}
	return len(sd.FilterPipeline) == 1 && sd.FilterPipeline[0].Name == "DCTDecode"
}

// decodeDCTStream декодирует сырой JPEG-поток (sd.Raw) с помощью стандартного image/jpeg.
func decodeDCTStream(sd *types.StreamDict) (image.Image, error) {
	if _, err := raw.ParseHeader(sd); err != nil {
		return nil, wrapImageError(err)
	}

	if len(sd.Raw) == 0 {
		return nil, fmt.Errorf("%w: empty DCTDecode stream", ErrCorruptedPixelData)
	}

	img, _, err := image.Decode(bytes.NewReader(sd.Raw))
	if err != nil {
		return nil, fmt.Errorf("%w: invalid JPEG data: %v", ErrCorruptedPixelData, err)
	}

	return img, nil
}

// convertCMYKToRGBA конвертирует массив сырых CMYK-байтов в image.RGBA с базовой формулой субтрактивного смешения.
func convertCMYKToRGBA(data []byte, width, height int) (*image.RGBA, error) {
	if !pixel.HasEnoughBytes(len(data), width, height, 4) {
		return nil, raw.ErrTruncatedData
	}

	dst := image.NewRGBA(image.Rect(0, 0, width, height))
	totalPixels := width * height

	for i := 0; i < totalPixels; i++ {
		offset := i * 4
		c := float64(data[offset]) / 255.0
		m := float64(data[offset+1]) / 255.0
		y := float64(data[offset+2]) / 255.0
		k := float64(data[offset+3]) / 255.0

		r := uint8(math.Round(255.0 * (1.0 - c) * (1.0 - k)))
		g := uint8(math.Round(255.0 * (1.0 - m) * (1.0 - k)))
		b := uint8(math.Round(255.0 * (1.0 - y) * (1.0 - k)))

		dstOffset := i * 4
		dst.Pix[dstOffset] = r
		dst.Pix[dstOffset+1] = g
		dst.Pix[dstOffset+2] = b
		dst.Pix[dstOffset+3] = 255
	}

	return dst, nil
}
