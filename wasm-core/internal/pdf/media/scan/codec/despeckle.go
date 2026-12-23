package codec

const (
	pixelMask2Bit   = 3
	despeckleRadius = 2
	minGrayCluster  = 6
)

// despeckle2Bit удаляет одиночные точки и мелкие серые пылинки/следы сгиба в 2-битном потоке.
func despeckle2Bit(packed []byte, stride, w, h int) {
	minSide := despeckleRadius*halfDivisor + minLumaSpan
	if w < minSide || h < minSide {
		return
	}
	for y := despeckleRadius; y < h-despeckleRadius; y++ {
		for x := despeckleRadius; x < w-despeckleRadius; x++ {
			cur := get2Bit(packed, stride, x, y)
			if cur == idxWhite || cur == idxAccentGray {
				continue
			}
			if isNoise2Bit(packed, stride, x, y, cur) {
				clear2Bit(packed, stride, x, y)
			}
		}
	}
}

func isNoise2Bit(packed []byte, stride, x, y int, cur uint8) bool {
	if cur == idxBlack {
		return isIsolatedBlack(packed, stride, x, y)
	}
	grayCount := 0
	for dy := -despeckleRadius; dy <= despeckleRadius; dy++ {
		for dx := -despeckleRadius; dx <= despeckleRadius; dx++ {
			v := get2Bit(packed, stride, x+dx, y+dy)
			if v == idxBlack || v == idxAccentGray {
				return false
			}
			if v == idxDarkGray {
				grayCount++
			}
		}
	}
	return grayCount < minGrayCluster
}

func isIsolatedBlack(packed []byte, stride, x, y int) bool {
	for dy := -minLumaSpan; dy <= minLumaSpan; dy++ {
		for dx := -minLumaSpan; dx <= minLumaSpan; dx++ {
			if (dx != 0 || dy != 0) && get2Bit(packed, stride, x+dx, y+dy) != idxWhite {
				return false
			}
		}
	}
	return true
}

func get2Bit(packed []byte, stride, x, y int) uint8 {
	shift := uint(maxShift2 - (x&maskTwoBit)*bitsTwoBit)
	return (packed[y*stride+(x/pxPerByte2)] >> shift) & pixelMask2Bit
}

func clear2Bit(packed []byte, stride, x, y int) {
	shift := uint(maxShift2 - (x&maskTwoBit)*bitsTwoBit)
	packed[y*stride+(x/pxPerByte2)] &^= pixelMask2Bit << shift
}
