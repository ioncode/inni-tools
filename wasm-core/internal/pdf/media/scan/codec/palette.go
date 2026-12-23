package codec

import "github.com/ioncode/inni-tools/internal/pdf/media/scan"

const (
	paletteSize2Bit  = 4
	halfDivisor      = 2
	thirdDivisor     = 3
	accentMinStepNum = 1
)

// buildPalette2Bit формирует динамическую 2-битную палитру (12 байт) на основе параметров скана.
func buildPalette2Bit(thresh, white uint8, accent [scan.RGBCount]uint8, hasAccent bool) []byte {
	pal := make([]byte, paletteSize2Bit*scan.RGBCount)
	setPaletteRGB(pal, idxWhite, palWhite, palWhite, palWhite)
	setPaletteRGB(pal, idxBlack, palBlack, palBlack, palBlack)

	if hasAccent {
		// При наличии акцента остаётся один серый слот — делаем его насыщенным (середина между чёрным и порогом),
		// чтобы бледные логотипы (грузовик) и тонкие линии не терялись.
		midGray := uint8((int(palBlack) + int(thresh)) / halfDivisor)
		setPaletteRGB(pal, idxDarkGray, midGray, midGray, midGray)
		setPaletteRGB(pal, idxAccentGray, accent[chR], accent[chG], accent[chB])
		return pal
	}

	darkGray := uint8(max(int(palBlack), int(thresh)-aaLowPad/halfDivisor))
	lightGray := uint8((int(thresh) + int(white)) / halfDivisor)
	if lightGray <= darkGray {
		lightGray = uint8(min(int(palWhite), int(darkGray)+(int(palWhite)-int(darkGray))/thirdDivisor))
	}
	setPaletteRGB(pal, idxDarkGray, darkGray, darkGray, darkGray)
	setPaletteRGB(pal, idxAccentGray, lightGray, lightGray, lightGray)
	return pal
}

// buildPalette4Bit формирует 16-цветную палитру (48 байт): 16 серых или 12 серых + 4 градации акцента.
func buildPalette4Bit(accent [scan.RGBCount]uint8, hasAccent bool) []byte {
	pal := make([]byte, paletteSize4Bit*scan.RGBCount)
	grayMaxIdx := maxIndex4Bit
	if hasAccent {
		grayMaxIdx = idxAccentBase4 - minSpan
	}

	lumaSpan := int(palWhite) - int(palBlack)
	for i := 0; i <= grayMaxIdx; i++ {
		v := uint8(int(palWhite) - (i*lumaSpan)/grayMaxIdx)
		setPaletteRGB(pal, uint8(i), v, v, v)
	}

	if !hasAccent {
		return pal
	}

	for step := range accentSlots4Bit {
		weight := step + accentMinStepNum
		r := blendWhiteChannel(accent[chR], weight, accentSlots4Bit)
		g := blendWhiteChannel(accent[chG], weight, accentSlots4Bit)
		b := blendWhiteChannel(accent[chB], weight, accentSlots4Bit)
		setPaletteRGB(pal, uint8(idxAccentBase4+step), r, g, b)
	}
	return pal
}

func setPaletteRGB(pal []byte, idx, r, g, b uint8) {
	off := int(idx) * scan.RGBCount
	pal[off+chR] = r
	pal[off+chG] = g
	pal[off+chB] = b
}

func blendWhiteChannel(ch uint8, weight, total int) uint8 {
	diff := int(palWhite) - int(ch)
	return uint8(int(palWhite) - (diff*weight)/total)
}
