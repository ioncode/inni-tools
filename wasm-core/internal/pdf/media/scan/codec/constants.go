package codec

const (
	// Параметры 2-битной упаковки (4 пикселя на байт).
	bitsTwoBit = 2
	pxPerByte2 = 4
	maskTwoBit = 3
	maxShift2  = 6

	// Размер предрасчитанной таблицы яркости (0..255) и границы.
	lumaTableSize = 256
	minLumaVal    = 0

	// Значения базовых оттенков серого в 2-битной палитре.
	palWhite     = 255
	palDarkGray  = 145
	palBlack     = 0
	palLightGray = 170

	// Индексы цветов в 2-битной палитре (0..3).
	idxWhite      uint8 = 0
	idxDarkGray   uint8 = 1
	idxBlack      uint8 = 2
	idxAccentGray uint8 = 3 // Акцентный цвет (при hasAccent) или светло-серый (в ч/б режиме)

	// Индексы цветовых каналов в RGB-массиве.
	chR = 0
	chG = 1
	chB = 2

	// Порог насыщенности при упаковке цветного акцента.
	packSatLimit = 14

	// Отступы от порога Отсу для сглаживания контуров (антиалиасинга).
	aaLowPad    = 22
	aaHighPad   = 44
	aaGrayHiPad = 44
)
