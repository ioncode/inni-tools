package codec

import "github.com/ioncode/inni-tools/internal/pdf/media/scan"

type pixelClassifier struct {
	lut       [lumaTableSize]uint8
	bits      int
	cut       uint8
	paper     uint8
	hasAccent bool
}

func newPixelClassifier(bits int, cut, paper uint8, hasAccent bool) pixelClassifier {
	var lut [lumaTableSize]uint8
	if bits == scan.BitsPerComponent4Bit {
		lut = buildLumaLUT4Bit(paper, hasAccent)
	} else {
		lut = buildLumaLUT2Bit(cut, paper, hasAccent)
	}
	return pixelClassifier{
		lut:       lut,
		bits:      bits,
		cut:       cut,
		paper:     paper,
		hasAccent: hasAccent,
	}
}

func (c *pixelClassifier) index(r, g, b uint8) uint8 {
	lum := scan.CalcLuma(r, g, b)
	if !c.hasAccent {
		return c.lut[lum]
	}

	hi := max(r, max(g, b))
	lo := min(r, min(g, b))
	isColor := (int(hi)-int(lo) > packSatLimit && hi > scan.MinColorVal) ||
		(b > r && b >= g && int(b)-int(r) >= scan.BlueInkMinDiff)
	if isColor && lum > minInkLum && lum < scan.MaxInkLum {
		return c.accentSlot(lum)
	}
	return c.lut[lum]
}

// accentSlot возвращает слот палитры для цветного пикселя:
// единичный индекс 3 для 2 бит или градацию 12..15 для 4 бит.
func (c *pixelClassifier) accentSlot(lum uint8) uint8 {
	if c.bits == scan.BitsPerComponent2Bit {
		return idxAccentGray
	}
	rng := max(minLumaSpan, int(c.paper)-int(c.cut))
	ink := max(minLumaVal, int(c.paper)-int(lum))
	lvl := min(accentSlots4Bit-minLumaSpan, ink*accentSlots4Bit/rng)
	return uint8(idxAccentBase4 + lvl)
}
