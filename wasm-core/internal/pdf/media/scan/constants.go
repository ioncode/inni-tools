package scan

const (
	// Размер гистограммы яркости (0..255) и сдвиг для 16-битных каналов.
	histSize   = 256
	shift16To8 = 8

	// Коэффициенты расчёта яркости по стандарту Rec. 601
	lumaWeightR   = 19595
	lumaWeightG   = 38470
	lumaWeightB   = 7471
	lumaRoundBias = 32768
	lumaShift     = 16

	// Геометрия и параметры субдискретизации при анализе страницы.
	minScanDim        = 64
	minSampleStep     = 4
	targetGridDivisor = 700
	bytesPerRGBA      = 4
	minSampleCount    = 100

	// Процентиль для определения яркости фона бумаги (белой точки).
	paperPercentile = 0.95

	// Границы коридора для зажима порога Отсу относительно фона бумаги.
	paperCutMin = 0.68
	paperCutMax = 0.84

	// Пороги гистограммы для отделения сканов от фотографий и полутоновых иллюстраций.
	minScanContrast    = 35
	otsuBandOffset     = 15
	minBackgroundRatio = 0.50
	minForegroundRatio = 0.001
	maxMidtoneRatio    = 0.24
	maxPhotoColorRatio = 0.22

	// Порог доли полутонов для выбора между 2-битным (4 цвета) и 4-битным (16 цветов) кодеками.
	simpleScanMaxMidtone = 0.025

	// Битность палитрового потока для сканов.
	BitsPerComponent2Bit = 2
	BitsPerComponent4Bit = 4

	// Пороги определения цветного акцента (общие со слоем упаковки).
	scanSatLimit   = 15
	BlueInkMinDiff = 14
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
	maxLumaVal = 255

	// Параметры усиления насыщенности бледных чернил (печати, подписи).
	inkBoostMultiplier = 2
	minInkChannelVal   = 20

	// Параметры поиска плоских серых заливок (карты, диаграммы, плашки) в средних тонах.
	shadeMinLuma      = 70
	shadeWhitePad     = 35
	shadeWindowWidth  = 16
	simpleScanMaxPeak = 0.025 // Пик > 2.5% пикселей в одном оттенке (окно 16) -> 4 бита

)
