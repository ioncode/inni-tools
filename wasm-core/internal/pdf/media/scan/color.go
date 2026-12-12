package scan

import (
	"image"
	"image/color"
)

// ExtractRGB извлекает 8-битные компоненты R, G, B пикселя без аллокации интерфейса color.Color.
func ExtractRGB(img image.Image, x, y int) (uint8, uint8, uint8) {
	switch src := img.(type) {
	case *image.RGBA:
		off := src.PixOffset(x, y)
		return src.Pix[off+chR], src.Pix[off+chG], src.Pix[off+chB]
	case *image.NRGBA:
		off := src.PixOffset(x, y)
		return src.Pix[off+chR], src.Pix[off+chG], src.Pix[off+chB]
	case *image.YCbCr:
		yOff := src.YOffset(x, y)
		cOff := src.COffset(x, y)
		return color.YCbCrToRGB(src.Y[yOff], src.Cb[cOff], src.Cr[cOff])
	case *image.Gray:
		off := src.PixOffset(x, y)
		v := src.Pix[off]
		return v, v, v
	default:
		r, g, b, _ := img.At(x, y).RGBA()
		return uint8(r >> shift16To8), uint8(g >> shift16To8), uint8(b >> shift16To8)
	}
}

// CalcLuma вычисляет яркость пикселя (0..255) через быстрый 16-битный сдвиг без деления.
func CalcLuma(r, g, b uint8) uint8 {
	num := int(r)*lumaWeightR + int(g)*lumaWeightG + int(b)*lumaWeightB + lumaRoundBias
	return uint8(num >> lumaShift)
}

// BoostInkColor делает бледные чернила печати или подписи более насыщенными и читаемыми на белом фоне.
func BoostInkColor(c [RGBCount]uint8) [RGBCount]uint8 {
	var out [RGBCount]uint8
	for i := range RGBCount {
		diff := maxLumaVal - int(c[i])
		val := max(maxLumaVal-diff*inkBoostMultiplier, minInkChannelVal)
		out[i] = uint8(val)
	}
	return out
}
