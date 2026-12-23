package codec

const pixelMask2Bit = 3

// despeckle2Bit удаляет изолированные одиночные точки шума в 2-битном потоке.
func despeckle2Bit(packed []byte, stride, w, h int) {
	if w < minDespeckleSide || h < minDespeckleSide {
		return
	}
	for y := minLumaSpan; y < h-minLumaSpan; y++ {
		for x := minLumaSpan; x < w-minLumaSpan; x++ {
			cur := get2Bit(packed, stride, x, y)
			if cur == idxWhite || cur == idxAccentGray {
				continue
			}
			if isIsolated2Bit(packed, stride, x, y) {
				clear2Bit(packed, stride, x, y)
			}
		}
	}
}

func isIsolated2Bit(packed []byte, stride, x, y int) bool {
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
