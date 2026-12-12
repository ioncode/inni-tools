package codec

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
			continue
		}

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

	return lut
}
