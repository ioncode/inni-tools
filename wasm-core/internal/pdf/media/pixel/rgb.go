package pixel

import (
	"fmt"
	"image"
)

// DecodeRGB преобразует плоский буфер 8-битных RGB-пикселей (3 байта на пиксель) в непрозрачный *image.RGBA.
func DecodeRGB(data []byte, width, height int) (*image.RGBA, error) {
	if !HasEnoughBytes(len(data), width, height, 3) {
		return nil, fmt.Errorf("pixel: insufficient RGB bytes for %dx%d (got %d)", width, height, len(data))
	}

	dst := image.NewRGBA(image.Rect(0, 0, width, height))
	totalPixels := width * height

	for i := 0; i < totalPixels; i++ {
		srcOff := i * 3
		dstOff := i * 4

		dst.Pix[dstOff] = data[srcOff]
		dst.Pix[dstOff+1] = data[srcOff+1]
		dst.Pix[dstOff+2] = data[srcOff+2]
		dst.Pix[dstOff+3] = 255
	}

	return dst, nil
}
