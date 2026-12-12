package codec

import "github.com/ioncode/inni-tools/internal/pdf/media/scan"

// pixelClassifier определяет индекс цвета в 2-битной палитре (0..3)
// на основе таблицы яркости и правил детекции цветного акцента.
type pixelClassifier struct {
	lut       [lumaTableSize]uint8
	hasAccent bool
}

// newPixelClassifier инициализирует классификатор с предрасчитанной таблицей яркости.
func newPixelClassifier(thresh uint8, hasAccent bool) pixelClassifier {
	return pixelClassifier{
		lut:       buildLumaLUT(thresh, hasAccent),
		hasAccent: hasAccent,
	}
}

// index возвращает индекс цвета палитры для заданных компонент R, G, B.
func (c *pixelClassifier) index(r, g, b uint8) uint8 {
	luma := scan.CalcLuma(r, g, b)
	if !c.hasAccent {
		return c.lut[luma]
	}

	hi := max(r, max(g, b))
	lo := min(r, min(g, b))
	isColor := (int(hi)-int(lo) > packSatLimit && hi > scan.MinColorVal) ||
		(b > r && b >= g && int(b)-int(r) >= scan.BlueInkMinDiff)

	if isColor && luma < scan.MaxInkLum {
		return idxAccentGray
	}
	return c.lut[luma]
}
