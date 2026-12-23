package codec

import "image"

// packRGBA упаковывает 32-битный буфер (RGBA или NRGBA) в 2-битный индексированный поток
// группами по 4 пикселя на байт с прямым строчным чтением среза Pix.
func packRGBA(pix []byte, strideIn int, rect, bounds image.Rectangle, packed []byte, strideOut int, cls *pixelClassifier) {
	w, h := bounds.Dx(), bounds.Dy()
	alignedW := w &^ maskTwoBit
	xStart := (bounds.Min.X - rect.Min.X) * bytesPerRGBA

	for y := range h {
		off := (bounds.Min.Y+y-rect.Min.Y)*strideIn + xStart
		dst := packed[y*strideOut:]
		byteIdx := 0

		for x := 0; x < alignedW; x += pxPerByte2 {
			i0 := cls.indexLocal(x, y, pix[off+chR], pix[off+chG], pix[off+chB])
			i1 := cls.indexLocal(x+pxOffset1, y, pix[off+pxBytes1+chR], pix[off+pxBytes1+chG], pix[off+pxBytes1+chB])
			i2 := cls.indexLocal(x+pxOffset2, y, pix[off+pxBytes2+chR], pix[off+pxBytes2+chG], pix[off+pxBytes2+chB])
			i3 := cls.indexLocal(x+pxOffset3, y, pix[off+pxBytes3+chR], pix[off+pxBytes3+chG], pix[off+pxBytes3+chB])

			dst[byteIdx] = (i0 << shiftPx0) | (i1 << shiftPx1) | (i2 << shiftPx2) | (i3 << shiftPx3)
			byteIdx++
			off += pxBytes4
		}

		for x := alignedW; x < w; x++ {
			shift := uint(maxShift2 - (x&maskTwoBit)*bitsTwoBit)
			dst[byteIdx] |= cls.indexLocal(x, y, pix[off+chR], pix[off+chG], pix[off+chB]) << shift
			off += bytesPerRGBA
		}
	}
}

func packRGBA4(pix []byte, strideIn int, rect, bounds image.Rectangle, packed []byte, strideOut int, cls *pixelClassifier) {
	w, h := bounds.Dx(), bounds.Dy()
	alignedW := w &^ maskFourBit
	xStart := (bounds.Min.X - rect.Min.X) * bytesPerRGBA

	for y := range h {
		off := (bounds.Min.Y+y-rect.Min.Y)*strideIn + xStart
		dst := packed[y*strideOut:]
		byteIdx := 0

		for x := 0; x < alignedW; x += pxPerByte4 {
			i0 := cls.index(pix[off+chR], pix[off+chG], pix[off+chB])
			i1 := cls.index(pix[off+pxBytes1+chR], pix[off+pxBytes1+chG], pix[off+pxBytes1+chB])
			dst[byteIdx] = (i0 << shiftHighNib) | i1
			byteIdx++
			off += pxBytes2
		}

		if alignedW < w {
			dst[byteIdx] = cls.index(pix[off+chR], pix[off+chG], pix[off+chB]) << shiftHighNib
		}
	}
}
