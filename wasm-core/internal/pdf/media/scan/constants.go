package scan

const (
	// Размер гистограммы яркости (0..255) и сдвиг для 16-битных каналов.
	histSize   = 256
	shift16To8 = 8

	// Коэффициенты расчёта яркости по стандарту Rec. 601 (в тысячных долях).
	lumaWeightR   = 299
	lumaWeightG   = 587
	lumaWeightB   = 114
	lumaRoundBias = 500
	lumaScale     = 1000

	// Геометрия и параметры субдискретизации при анализе страницы.
	minScanDim     = 64
	sampleStep     = 4
	minSampleCount = 100

	// Процентиль для определения яркости фона бумаги (белой точки).
	paperPercentile = 0.90

	// Границы коридора для зажима порога Отсу относительно фона бумаги.
	paperCutMin = 0.68
	paperCutMax = 0.84

	// Пороги гистограммы для отделения сканов от фотографий и полутоновых иллюстраций.
	minScanContrast    = 35
	otsuBandOffset     = 25
	minBackgroundRatio = 0.50
	minForegroundRatio = 0.004
	maxMidtoneRatio    = 0.24
	maxPhotoColorRatio = 0.22

	// Пороги определения цветного акцента (общие со слоем упаковки).
	scanSatLimit   = 15
	BlueInkMinDiff = 7
	MinColorVal    = 45
	MaxInkLum      = 238

	// Минимальная доля цветных пикселей от всех тёмных пикселей для включения режима акцента.
	minAccentRatio = 0.002

	// Количество цветовых каналов RGB (общее со слоем упаковки).
	RGBCount = 3
	chR      = 0
	chG      = 1
	chB      = 2

	// Вспомогательные границы для алгоритма Отсу.
	minLumaVal = 0
	maxLumaVal = 255

	// Параметры усиления насыщенности бледных чернил (печати, подписи).
	inkBoostMultiplier = 2
	minInkChannelVal   = 20
)
