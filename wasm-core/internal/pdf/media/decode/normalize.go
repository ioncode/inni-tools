package decode

import (
	"image"
	"math"

	"github.com/ioncode/inni-tools/internal/pdf/media/pixel"
	"github.com/ioncode/inni-tools/internal/pdf/media/raw"
)

// toGray приводит любое декодированное image.Image к *image.Gray (для SMask).
func toGray(img image.Image) *image.Gray {
	if grayImg, ok := img.(*image.Gray); ok {
		return grayImg
	}

	bounds := img.Bounds()
	w, h := bounds.Dx(), bounds.Dy()
	dst := image.NewGray(image.Rect(0, 0, w, h))

	for y := 0; y < h; y++ {
		for x := 0; x < w; x++ {
			dst.Set(x, y, img.At(bounds.Min.X+x, bounds.Min.Y+y))
		}
	}

	return dst
}

// normalizeDecodedImage при необходимости нормализует стандартное декодированное изображение
// (например, переводит *image.CMYK в *image.RGBA).
func normalizeDecodedImage(img image.Image) image.Image {
	cmykImg, ok := img.(*image.CMYK)
	if !ok {
		return img
	}

	bounds := cmykImg.Bounds()
	w, h := bounds.Dx(), bounds.Dy()
	dst := image.NewRGBA(image.Rect(0, 0, w, h))

	for y := 0; y < h; y++ {
		for x := 0; x < w; x++ {
			off := y*cmykImg.Stride + x*4
			c := float64(cmykImg.Pix[off]) / 255.0
			m := float64(cmykImg.Pix[off+1]) / 255.0
			yg := float64(cmykImg.Pix[off+2]) / 255.0
			k := float64(cmykImg.Pix[off+3]) / 255.0

			dstOff := y*dst.Stride + x*4
			dst.Pix[dstOff] = uint8(math.Round(255.0 * (1.0 - c) * (1.0 - k)))
			dst.Pix[dstOff+1] = uint8(math.Round(255.0 * (1.0 - m) * (1.0 - k)))
			dst.Pix[dstOff+2] = uint8(math.Round(255.0 * (1.0 - yg) * (1.0 - k)))
			dst.Pix[dstOff+3] = 255
		}
	}

	return dst
}

// convertCMYKToRGBA конвертирует массив сырых CMYK-байтов в *image.RGBA.
func convertCMYKToRGBA(data []byte, width, height int) (*image.RGBA, error) {
	if !pixel.HasEnoughBytes(len(data), width, height, 4) {
		return nil, raw.ErrTruncatedData
	}

	dst := image.NewRGBA(image.Rect(0, 0, width, height))
	totalPixels := width * height

	for i := 0; i < totalPixels; i++ {
		off := i * 4
		c := float64(data[off]) / 255.0
		m := float64(data[off+1]) / 255.0
		y := float64(data[off+2]) / 255.0
		k := float64(data[off+3]) / 255.0

		dst.Pix[off] = uint8(math.Round(255.0 * (1.0 - c) * (1.0 - k)))
		dst.Pix[off+1] = uint8(math.Round(255.0 * (1.0 - m) * (1.0 - k)))
		dst.Pix[off+2] = uint8(math.Round(255.0 * (1.0 - y) * (1.0 - k)))
		dst.Pix[off+3] = 255
	}

	return dst, nil
}
