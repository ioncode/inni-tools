package codec

import (
	"image"

	"github.com/ioncode/inni-tools/internal/pdf/media/scan"
)

// packTwoBitIndexed преобразует изображение в 2-битный индексированный поток (4 цвета)
// с использованием таблицы яркости и выравниванием каждой строки по границе байта.
func packTwoBitIndexed(img image.Image, thresh uint8, accent [scan.RGBCount]uint8, hasAccent bool) ([]byte, []byte) {
	bounds := img.Bounds()
	w, h := bounds.Dx(), bounds.Dy()
	stride := (w + pxPerByte2 - 1) / pxPerByte2
	packed := make([]byte, stride*h)

	fourthR, fourthG, fourthB := accent[chR], accent[chG], accent[chB]
	if !hasAccent {
		fourthR, fourthG, fourthB = palLightGray, palLightGray, palLightGray
	}

	palette := []byte{
		palWhite, palWhite, palWhite,
		palDarkGray, palDarkGray, palDarkGray,
		palBlack, palBlack, palBlack,
		fourthR, fourthG, fourthB,
	}

	lumaLUT := buildLumaLUT(thresh, hasAccent)

	for y := range h {
		rowStart := y * stride
		srcY := bounds.Min.Y + y
		for x := range w {
			r, g, b := scan.ExtractRGB(img, bounds.Min.X+x, srcY)
			luma := scan.CalcLuma(r, g, b)

			var colorIdx uint8
			if hasAccent {
				hi := max(r, max(g, b))
				lo := min(r, min(g, b))
				isColorInk := (int(hi)-int(lo) > packSatLimit && hi > scan.MinColorVal) ||
					(max(g, b) > r && int(max(g, b))-int(r) >= scan.BlueInkMinDiff)
				if isColorInk && luma < scan.MaxInkLum {
					colorIdx = idxAccentGray
				} else {
					colorIdx = lumaLUT[luma]
				}
			} else {
				colorIdx = lumaLUT[luma]
			}

			shift := uint(maxShift2 - (x&maskTwoBit)*bitsTwoBit)
			packed[rowStart+(x/pxPerByte2)] |= colorIdx << shift
		}
	}

	return packed, palette
}

// buildLumaLUT формирует таблицу из 256 записей для мгновенного сопоставления яркости индексу палитры.
func buildLumaLUT(thresh uint8, hasAccent bool) [lumaTableSize]uint8 {
	var lut [lumaTableSize]uint8
	lowCut := uint8(max(minLumaVal, int(thresh)-aaLowPad))
	highCut := uint8(min(palWhite, int(thresh)+aaHighPad))
	grayHighCut := uint8(min(palWhite, int(thresh)+aaGrayHiPad))

	for lvl := range lumaTableSize {
		v := uint8(lvl)
		if hasAccent {
			switch {
			case v >= highCut:
				lut[lvl] = idxWhite
			case v >= lowCut:
				lut[lvl] = idxDarkGray
			default:
				lut[lvl] = idxBlack
			}
		} else {
			switch {
			case v >= grayHighCut:
				lut[lvl] = idxWhite
			case v >= thresh:
				lut[lvl] = idxAccentGray
			case v >= lowCut:
				lut[lvl] = idxDarkGray
			default:
				lut[lvl] = idxBlack
			}
		}
	}

	return lut
}
