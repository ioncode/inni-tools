package codec

import (
	"image"

	"github.com/ioncode/inni-tools/internal/pdf/media/scan"
)

func packGeneric(img image.Image, packed []byte, stride int, cls *pixelClassifier) {
	bounds := img.Bounds()
	w, h := bounds.Dx(), bounds.Dy()
	for y := range h {
		rowStart, srcY := y*stride, bounds.Min.Y+y
		for x := range w {
			r, g, b := scan.ExtractRGB(img, bounds.Min.X+x, srcY)
			shift := uint(maxShift2 - (x&maskTwoBit)*bitsTwoBit)
			packed[rowStart+(x/pxPerByte2)] |= cls.indexLocal(x, y, r, g, b) << shift
		}
	}
}

func packGeneric4(img image.Image, packed []byte, stride int, cls *pixelClassifier) {
	bounds := img.Bounds()
	w, h := bounds.Dx(), bounds.Dy()
	for y := range h {
		rowStart, srcY := y*stride, bounds.Min.Y+y
		for x := range w {
			r, g, b := scan.ExtractRGB(img, bounds.Min.X+x, srcY)
			idx := cls.index(r, g, b)
			if x&maskFourBit == 0 {
				packed[rowStart+(x/pxPerByte4)] |= idx << shiftHighNib
			} else {
				packed[rowStart+(x/pxPerByte4)] |= idx
			}
		}
	}
}

func packTwoBitIndexed(img image.Image, analysis scan.Analysis) ([]byte, []byte) {
	b := img.Bounds()
	stride := (b.Dx() + pxPerByte2 - minLumaSpan) / pxPerByte2
	packed := make([]byte, stride*b.Dy())
	integral := buildLumaIntegral(img)
	cls := newPixelClassifier(scan.BitsPerComponent2Bit, analysis.Threshold, analysis.WhiteLevel, analysis.HasAccent, &integral)

	switch src := img.(type) {
	case *image.RGBA:
		packRGBA(src.Pix, src.Stride, src.Rect, b, packed, stride, &cls)
	case *image.NRGBA:
		packRGBA(src.Pix, src.Stride, src.Rect, b, packed, stride, &cls)
	case *image.YCbCr:
		packYCbCr(src, packed, stride, &cls)
	default:
		packGeneric(img, packed, stride, &cls)
	}
	despeckle2Bit(packed, stride, b.Dx(), b.Dy())
	return packed, buildPalette2Bit(analysis.Threshold, analysis.WhiteLevel, analysis.AccentRGB, analysis.HasAccent)
}

func packFourBitIndexed(img image.Image, analysis scan.Analysis) ([]byte, []byte) {
	b := img.Bounds()
	stride := (b.Dx() + pxPerByte4 - minLumaSpan) / pxPerByte4
	packed := make([]byte, stride*b.Dy())
	cls := newPixelClassifier(scan.BitsPerComponent4Bit, analysis.Threshold, analysis.WhiteLevel, analysis.HasAccent, nil)

	switch src := img.(type) {
	case *image.RGBA:
		packRGBA4(src.Pix, src.Stride, src.Rect, b, packed, stride, &cls)
	case *image.NRGBA:
		packRGBA4(src.Pix, src.Stride, src.Rect, b, packed, stride, &cls)
	case *image.YCbCr:
		packYCbCr4(src, packed, stride, &cls)
	default:
		packGeneric4(img, packed, stride, &cls)
	}

	return packed, buildPalette4Bit(analysis.AccentRGB, analysis.HasAccent)
}
