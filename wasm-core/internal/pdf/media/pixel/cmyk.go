package pixel

import (
	"fmt"
	"image"
	"math"
)

// DecodeCMYK проверяет достаточность байтов 8-битного CMYK-потока (4 байта на пиксель)
// и преобразует его в непрозрачное изображение *image.RGBA.
func DecodeCMYK(data []byte, width, height int) (*image.RGBA, error) {
	if !HasEnoughBytes(len(data), width, height, 4) {
		return nil, fmt.Errorf("pixel: insufficient CMYK bytes for %dx%d (got %d)", width, height, len(data))
	}

	return ConvertCMYKToRGBA(data, width, height), nil
}

// ConvertCMYKToRGBA выполняет попиксельное преобразование 8-битных CMYK-каналов в RGBA
// по стандартной формуле субтрактивного смешения.
func ConvertCMYKToRGBA(data []byte, width, height int) *image.RGBA {
	dst := image.NewRGBA(image.Rect(0, 0, width, height))
	totalPixels := width * height

	for i := 0; i < totalPixels; i++ {
		off := i * 4
		c := float64(data[off]) / 255.0
		m := float64(data[off+1]) / 255.0
		y := float64(data[off+2]) / 255.0
		k := float64(data[off+3]) / 255.0

		r := uint8(math.Round(255.0 * (1.0 - c) * (1.0 - k)))
		g := uint8(math.Round(255.0 * (1.0 - m) * (1.0 - k)))
		b := uint8(math.Round(255.0 * (1.0 - y) * (1.0 - k)))

		dst.Pix[off] = r
		dst.Pix[off+1] = g
		dst.Pix[off+2] = b
		dst.Pix[off+3] = 255
	}

	return dst
}
