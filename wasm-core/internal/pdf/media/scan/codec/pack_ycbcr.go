package codec

import (
	"image"
	"image/color"
)

func ycbcrShifts(ratio image.YCbCrSubsampleRatio) (xShift, yShift uint) {
	switch ratio {
	case image.YCbCrSubsampleRatio444:
		return subShiftNone, subShiftNone
	case image.YCbCrSubsampleRatio422:
		return subShiftHalf, subShiftNone
	default:
		return subShiftHalf, subShiftHalf
	}
}

func packYCbCr(src *image.YCbCr, packed []byte, stride int, cls *pixelClassifier) {
	b := src.Bounds()
	w, h := b.Dx(), b.Dy()
	alignedW := w &^ maskTwoBit
	xShift, yShift := ycbcrShifts(src.SubsampleRatio)
	cMinX := src.Rect.Min.X >> xShift
	cMinY := src.Rect.Min.Y >> yShift

	for y := range h {
		srcY := b.Min.Y + y
		yBase := (srcY-src.Rect.Min.Y)*src.YStride - src.Rect.Min.X
		cBase := ((srcY>>yShift)-cMinY)*src.CStride - cMinX
		dst := packed[y*stride:]
		byteIdx := 0

		for x := 0; x < alignedW; x += pxPerByte2 {
			sx := b.Min.X + x
			c0 := cBase + (sx >> xShift)
			r0, g0, b0 := color.YCbCrToRGB(src.Y[yBase+sx], src.Cb[c0], src.Cr[c0])

			sx1 := sx + pxOffset1
			c1 := cBase + (sx1 >> xShift)
			r1, g1, b1 := color.YCbCrToRGB(src.Y[yBase+sx1], src.Cb[c1], src.Cr[c1])

			sx2 := sx + pxOffset2
			c2 := cBase + (sx2 >> xShift)
			r2, g2, b2 := color.YCbCrToRGB(src.Y[yBase+sx2], src.Cb[c2], src.Cr[c2])

			sx3 := sx + pxOffset3
			c3 := cBase + (sx3 >> xShift)
			r3, g3, b3 := color.YCbCrToRGB(src.Y[yBase+sx3], src.Cb[c3], src.Cr[c3])

			dst[byteIdx] = (cls.indexLocal(x, y, r0, g0, b0) << shiftPx0) |
				(cls.indexLocal(x+pxOffset1, y, r1, g1, b1) << shiftPx1) |
				(cls.indexLocal(x+pxOffset2, y, r2, g2, b2) << shiftPx2) |
				(cls.indexLocal(x+pxOffset3, y, r3, g3, b3) << shiftPx3)
			byteIdx++
		}

		for x := alignedW; x < w; x++ {
			sx := b.Min.X + x
			cOff := cBase + (sx >> xShift)
			r, g, bl := color.YCbCrToRGB(src.Y[yBase+sx], src.Cb[cOff], src.Cr[cOff])
			shift := uint(maxShift2 - (x&maskTwoBit)*bitsTwoBit)
			dst[byteIdx] |= cls.indexLocal(x, y, r, g, bl) << shift
		}
	}
}

// packYCbCr4 упаковывает изображение YCbCr в 4-битный индексированный поток (2 пикселя на байт).
func packYCbCr4(src *image.YCbCr, packed []byte, stride int, cls *pixelClassifier) {
	b := src.Bounds()
	w, h := b.Dx(), b.Dy()
	alignedW := w &^ maskFourBit
	xShift, yShift := ycbcrShifts(src.SubsampleRatio)
	cMinX := src.Rect.Min.X >> xShift
	cMinY := src.Rect.Min.Y >> yShift

	for y := range h {
		srcY := b.Min.Y + y
		yBase := (srcY-src.Rect.Min.Y)*src.YStride - src.Rect.Min.X
		cBase := ((srcY>>yShift)-cMinY)*src.CStride - cMinX
		dst := packed[y*stride:]
		byteIdx := 0

		for x := 0; x < alignedW; x += pxPerByte4 {
			sx := b.Min.X + x
			c0 := cBase + (sx >> xShift)
			r0, g0, b0 := color.YCbCrToRGB(src.Y[yBase+sx], src.Cb[c0], src.Cr[c0])

			sx1 := sx + pxOffset1
			c1 := cBase + (sx1 >> xShift)
			r1, g1, b1 := color.YCbCrToRGB(src.Y[yBase+sx1], src.Cb[c1], src.Cr[c1])

			dst[byteIdx] = (cls.index(r0, g0, b0) << shiftHighNib) | cls.index(r1, g1, b1)
			byteIdx++
		}

		if alignedW < w {
			sx := b.Min.X + alignedW
			cOff := cBase + (sx >> xShift)
			r, g, bl := color.YCbCrToRGB(src.Y[yBase+sx], src.Cb[cOff], src.Cr[cOff])
			dst[byteIdx] = cls.index(r, g, bl) << shiftHighNib
		}
	}
}
