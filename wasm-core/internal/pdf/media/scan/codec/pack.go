package codec

import (
	"image"

	"github.com/ioncode/inni-tools/internal/pdf/media/scan"
)

func buildPalette(accent [scan.RGBCount]uint8, hasAccent bool) []byte {
	r, g, b := accent[chR], accent[chG], accent[chB]
	if !hasAccent {
		r, g, b = palLightGray, palLightGray, palLightGray
	}
	return []byte{
		palWhite, palWhite, palWhite,
		palDarkGray, palDarkGray, palDarkGray,
		palBlack, palBlack, palBlack,
		r, g, b,
	}
}

func packGeneric(img image.Image, packed []byte, stride int, cls *pixelClassifier) {
	bounds := img.Bounds()
	w, h := bounds.Dx(), bounds.Dy()
	for y := range h {
		rowStart, srcY := y*stride, bounds.Min.Y+y
		for x := range w {
			r, g, b := scan.ExtractRGB(img, bounds.Min.X+x, srcY)
			shift := uint(maxShift2 - (x&maskTwoBit)*bitsTwoBit)
			packed[rowStart+(x/pxPerByte2)] |= cls.index(r, g, b) << shift
		}
	}
}

func packTwoBitIndexed(img image.Image, thresh uint8, accent [scan.RGBCount]uint8, hasAccent bool) ([]byte, []byte) {
	b := img.Bounds()
	stride := (b.Dx() + pxPerByte2 - 1) / pxPerByte2
	packed := make([]byte, stride*b.Dy())
	cls := newPixelClassifier(thresh, hasAccent)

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

	return packed, buildPalette(accent, hasAccent)
}
