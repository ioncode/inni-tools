package codec

import (
	"image"
	"image/color"
)

// packYCbCr упаковывает изображение формата YCbCr в 2-битный индексированный поток
// группами по 4 пикселя на байт без аллокаций и повторных вызовов интерфейса.
func packYCbCr(src *image.YCbCr, packed []byte, stride int, cls *pixelClassifier) {
	b := src.Bounds()
	w, h := b.Dx(), b.Dy()
	alignedW := w &^ maskTwoBit

	for y := range h {
		srcY := b.Min.Y + y
		yRow := (srcY - src.Rect.Min.Y) * src.YStride
		dst := packed[y*stride:]
		byteIdx := 0

		for x := 0; x < alignedW; x += pxPerByte2 {
			sx := b.Min.X + x
			cOff0 := src.COffset(sx, srcY)
			r0, g0, b0 := color.YCbCrToRGB(src.Y[yRow+sx-src.Rect.Min.X], src.Cb[cOff0], src.Cr[cOff0])

			cOff1 := src.COffset(sx+pxOffset1, srcY)
			r1, g1, b1 := color.YCbCrToRGB(src.Y[yRow+sx+pxOffset1-src.Rect.Min.X], src.Cb[cOff1], src.Cr[cOff1])

			cOff2 := src.COffset(sx+pxOffset2, srcY)
			r2, g2, b2 := color.YCbCrToRGB(src.Y[yRow+sx+pxOffset2-src.Rect.Min.X], src.Cb[cOff2], src.Cr[cOff2])

			cOff3 := src.COffset(sx+pxOffset3, srcY)
			r3, g3, b3 := color.YCbCrToRGB(src.Y[yRow+sx+pxOffset3-src.Rect.Min.X], src.Cb[cOff3], src.Cr[cOff3])

			dst[byteIdx] = (cls.index(r0, g0, b0) << shiftPx0) |
				(cls.index(r1, g1, b1) << shiftPx1) |
				(cls.index(r2, g2, b2) << shiftPx2) |
				(cls.index(r3, g3, b3) << shiftPx3)
			byteIdx++
		}

		for x := alignedW; x < w; x++ {
			sx := b.Min.X + x
			cOff := src.COffset(sx, srcY)
			r, g, bl := color.YCbCrToRGB(src.Y[yRow+sx-src.Rect.Min.X], src.Cb[cOff], src.Cr[cOff])
			shift := uint(maxShift2 - (x&maskTwoBit)*bitsTwoBit)
			dst[byteIdx] |= cls.index(r, g, bl) << shift
		}
	}
}
