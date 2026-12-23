package scan

// findPercentile возвращает уровень яркости, соответствующий заданному процентилю.
func findPercentile(hist [histSize]int, total int, pct float64) uint8 {
	target := int(float64(total) * pct)
	var acc int
	for lvl := range histSize {
		acc += hist[lvl]
		if acc >= target {
			return uint8(lvl)
		}
	}
	return maxLumaVal
}

// countDarkSamples возвращает число сэмплов, яркость которых ниже заданного порога.
func countDarkSamples(hist [histSize]int, thresh uint8) int {
	var dark int
	for lvl := range int(thresh) {
		dark += hist[lvl]
	}
	return dark
}

// evaluateHistogram проверяет профиль гистограммы и возвращает флаг скана,
// долю полутонов у порога Отсу и максимальный локальный пик серых заливок.
func evaluateHistogram(hist [histSize]int, total int, otsu, white uint8) (isScan bool, midRatio, peakShadeRatio float64) {
	bgCnt, fgCnt, midCnt := countBands(hist, otsu)
	peakCnt := maxShadeWindow(hist, white)
	totF := float64(total)
	midRatio = float64(midCnt) / totF
	peakShadeRatio = float64(peakCnt) / totF
	isScan = float64(bgCnt)/totF >= minBackgroundRatio &&
		float64(fgCnt)/totF >= minForegroundRatio &&
		midRatio <= maxMidtoneRatio
	return isScan, midRatio, peakShadeRatio
}

func countBands(hist [histSize]int, otsu uint8) (bgCnt, fgCnt, midCnt int) {
	cut := int(otsu)
	lowBand := cut - otsuBandOffset
	highBand := cut + otsuBandOffset

	for lvl, cnt := range hist {
		if lvl < cut {
			fgCnt += cnt
		} else {
			bgCnt += cnt
		}
		if lvl >= lowBand && lvl <= highBand {
			midCnt += cnt
		}
	}
	return bgCnt, fgCnt, midCnt
}

func maxShadeWindow(hist [histSize]int, white uint8) int {
	hi := int(white) - shadeWhitePad
	if hi-shadeMinLuma < shadeWindowWidth {
		return 0
	}
	winSum := 0
	for i := shadeMinLuma; i < shadeMinLuma+shadeWindowWidth; i++ {
		winSum += hist[i]
	}
	best := winSum
	for i := shadeMinLuma + shadeWindowWidth; i <= hi; i++ {
		winSum += hist[i] - hist[i-shadeWindowWidth]
		if winSum > best {
			best = winSum
		}
	}
	return best
}
