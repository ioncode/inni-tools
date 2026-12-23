package codec

func buildLumaLUT2Bit(thresh, white uint8, hasAccent bool) [lumaTableSize]uint8 {
	var lut [lumaTableSize]uint8
	darkCut := max(minLumaVal, int(thresh)-aaLowPad)
	paperCut := min(int(white)-paperSafePad2Bit, int(thresh)+aaHighPad)
	for lvl := range lumaTableSize {
		switch {
		case lvl >= paperCut:
			lut[lvl] = idxWhite
		case lvl < darkCut:
			lut[lvl] = idxBlack
		case !hasAccent && lvl >= int(thresh):
			lut[lvl] = idxAccentGray
		default:
			lut[lvl] = idxDarkGray
		}
	}
	return lut
}

func buildLumaLUT4Bit(thresh, white uint8, hasAccent bool) [lumaTableSize]uint8 {
	var lut [lumaTableSize]uint8
	maxSlot := maxIndex4Bit
	if hasAccent {
		maxSlot = idxAccentBase4 - minLumaSpan
	}

	lo := max(minLumaVal, int(thresh)-blackCutPad4)
	hi := max(lo+minLumaSpan, int(white)-paperSafePad4Bit)
	span := hi - lo

	for lvl := range lumaTableSize {
		switch {
		case lvl <= lo:
			lut[lvl] = uint8(maxSlot)
		case lvl < hi:
			lut[lvl] = uint8((hi - lvl) * maxSlot / span)
		default:
			lut[lvl] = idxWhite
		}
	}
	return lut
}
