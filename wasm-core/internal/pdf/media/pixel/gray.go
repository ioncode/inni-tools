package pixel

import (
	"fmt"
	"image"
)

// DecodeGray преобразует плоский буфер 8-битных оттенков серого (1 байт на пиксель) в *image.Gray.
func DecodeGray(data []byte, width, height int) (*image.Gray, error) {
	if !HasEnoughBytes(len(data), width, height, 1) {
		return nil, fmt.Errorf("pixel: insufficient Gray bytes for %dx%d (got %d)", width, height, len(data))
	}

	dst := image.NewGray(image.Rect(0, 0, width, height))
	copy(dst.Pix, data[:width*height])

	return dst, nil
}
