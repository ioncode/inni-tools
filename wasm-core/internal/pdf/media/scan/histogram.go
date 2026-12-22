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

// evaluateHistogram проверяет профиль гистограммы и возвращает флаг скана и долю полутонов.
func evaluateHistogram(hist [histSize]int, total int, otsu uint8) (bool, float64) {
	bgCnt, fgCnt, midCnt := countBands(hist, otsu)
	totF := float64(total)
	midRatio := float64(midCnt) / totF
	valid := float64(bgCnt)/totF >= minBackgroundRatio &&
		float64(fgCnt)/totF >= minForegroundRatio &&
		midRatio <= maxMidtoneRatio
	return valid, midRatio
}

// countDarkSamples возвращает число сэмплов, яркость которых ниже заданного порога.
func countDarkSamples(hist [histSize]int, thresh uint8) int {
	var dark int
	for lvl := range int(thresh) {
		dark += hist[lvl]
	}
	return dark
}

// countBands подсчитывает количество сэмплов в трёх зонах яркости относительно порога Отсу:
// передний план (текст/линии), фон бумаги и переходная полоса полутонов.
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
