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
// долю полутонов у порога Отсу и долю промежуточных серых заливок.
func evaluateHistogram(hist [histSize]int, total int, otsu, white uint8) (isScan bool, midRatio, shadeRatio float64) {
	bgCnt, fgCnt, midCnt, shadeCnt := countBands(hist, otsu, white)
	totF := float64(total)
	midRatio = float64(midCnt) / totF
	shadeRatio = float64(shadeCnt) / totF
	isScan = float64(bgCnt)/totF >= minBackgroundRatio &&
		float64(fgCnt)/totF >= minForegroundRatio &&
		midRatio <= maxMidtoneRatio
	return isScan, midRatio, shadeRatio
}

// countBands подсчитывает сэмплы в четырёх зонах яркости:
// фон бумаги, передний план (текст), узкая полоса у порога Отсу и широкая зона серых заливок.
func countBands(hist [histSize]int, otsu, white uint8) (bgCnt, fgCnt, midCnt, shadeCnt int) {
	cut := int(otsu)
	lowBand := cut - otsuBandOffset
	highBand := cut + otsuBandOffset
	shadeHigh := max(shadeMinLuma+1, int(white)-shadeWhitePad)

	for lvl, cnt := range hist {
		if lvl < cut {
			fgCnt += cnt
		} else {
			bgCnt += cnt
		}
		if lvl >= lowBand && lvl <= highBand {
			midCnt += cnt
		}
		if lvl >= shadeMinLuma && lvl <= shadeHigh {
			shadeCnt += cnt
		}
	}
	return bgCnt, fgCnt, midCnt, shadeCnt
}
