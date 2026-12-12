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

// hasScanHistogramProfile проверяет, что гистограмма имеет выраженный фон бумаги,
// достаточную долю текста и не содержит избытка полутонов, характерного для фотографий.
func hasScanHistogramProfile(hist [histSize]int, total int, otsu uint8) bool {
	var bgCnt, fgCnt, midCnt int
	lowBand := int(otsu) - otsuBandOffset
	highBand := int(otsu) + otsuBandOffset

	for lvl, cnt := range hist {
		switch {
		case lvl < lowBand:
			fgCnt += cnt
		case lvl > highBand:
			bgCnt += cnt
		default:
			midCnt += cnt
		}
	}

	totF := float64(total)
	return float64(bgCnt)/totF >= minBackgroundRatio &&
		float64(fgCnt)/totF >= minForegroundRatio &&
		float64(midCnt)/totF <= maxMidtoneRatio
}

// countDarkSamples возвращает число сэмплов, яркость которых ниже заданного порога.
func countDarkSamples(hist [histSize]int, thresh uint8) int {
	var dark int
	for lvl := range int(thresh) {
		dark += hist[lvl]
	}
	return dark
}
