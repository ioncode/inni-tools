package scan

// inkBucket накапливает количество и сумму RGB-каналов для одного цветового тона чернил.
type inkBucket struct {
	count int
	sum   [RGBCount]int64
}

func (b *inkBucket) add(r, g, bl uint8) {
	b.count++
	b.sum[chR] += int64(r)
	b.sum[chG] += int64(g)
	b.sum[chB] += int64(bl)
}

func (b inkBucket) averageBoosted() [RGBCount]uint8 {
	cnt := int64(b.count)
	return BoostInkColor([RGBCount]uint8{
		uint8(b.sum[chR] / cnt),
		uint8(b.sum[chG] / cnt),
		uint8(b.sum[chB] / cnt),
	})
}

// inkTracker раздельно учитывает холодные (синие/фиолетовые) и тёплые (красные) чернила,
// исключая их взаимную нейтрализацию в серый цвет.
type inkTracker struct {
	blue inkBucket
	red  inkBucket
}

// add распределяет цветной пиксель в корзину синих или красных чернил.
func (t *inkTracker) add(r, g, b uint8) {
	switch {
	case b > r || g > r:
		t.blue.add(r, g, b)
	case r > g:
		t.red.add(r, g, b)
	}
}

// total возвращает общее количество обнаруженных цветных пикселей.
func (t inkTracker) total() int {
	return t.blue.count + t.red.count
}

// resolve определяет наличие значимого цветного акцента и возвращает его усиленный RGB-цвет.
func (t inkTracker) resolve(darkSamples int) ([RGBCount]uint8, bool) {
	winner := t.blue
	if t.red.count > t.blue.count {
		winner = t.red
	}
	if winner.count == 0 || darkSamples == 0 {
		return [RGBCount]uint8{}, false
	}
	if float64(winner.count)/float64(darkSamples) < minAccentRatio {
		return [RGBCount]uint8{}, false
	}
	return winner.averageBoosted(), true
}
