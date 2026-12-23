package codec

import "compress/zlib"

const (
	// Параметры 2-битной упаковки (4 пикселя на байт) и сдвиги для быстрой сборки байта.
	bitsTwoBit   = 2
	pxPerByte2   = 4
	maskTwoBit   = 3
	maxShift2    = 6
	shiftPx0     = 6
	shiftPx1     = 4
	shiftPx2     = 2
	shiftPx3     = 0
	pxOffset1    = 1
	pxOffset2    = 2
	pxOffset3    = 3
	subShiftNone = 0
	subShiftHalf = 1

	// Уровень сжатия FlateDecode (оптимальный баланс скорости и размера для WASM).
	zlibCompressionLevel = zlib.DefaultCompression

	// Размер предрасчитанной таблицы яркости (0..255) и границы.
	lumaTableSize = 256
	minLumaVal    = 0
	minLumaSpan   = 1

	// Индексы цветов в 2-битной палитре (0..3).
	idxWhite      uint8 = 0
	idxDarkGray   uint8 = 1
	idxBlack      uint8 = 2
	idxAccentGray uint8 = 3

	// Индексы цветовых каналов в RGB-массиве.
	chR = 0
	chG = 1
	chB = 2

	// Порог насыщенности при упаковке цветного акцента.
	packSatLimit = 14

	// Смещения байтов для группы из 4 пикселей в 32-битном буфере (RGBA / NRGBA).
	bytesPerRGBA = 4
	pxBytes1     = 4
	pxBytes2     = 8
	pxBytes3     = 12
	pxBytes4     = 16

	// Параметры 4-битной упаковки (2 пикселя на байт) и сдвиги нибблов.
	bitsFourBit  = 4
	pxPerByte4   = 2
	maskFourBit  = 1
	shiftHighNib = 4

	// Размеры и распределение слотов 4-битной палитры (16 цветов).
	paletteSize4Bit = 16
	accentSlots4Bit = 4  // Индексы 12..15 для 4 градаций насыщенности акцента
	idxAccentBase4  = 12 // Начальный индекс акцентного цвета в 4-битной палитре
	maxIndex4Bit    = 15

	// Реалистичный типографский чёрный и белый для палитр.
	palWhite = 255
	palBlack = 10

	minSpan = 1

	// Сбалансированные отступы для 2-битного режима (плотный текст + сохранение бледных водяных знаков).
	aaLowPad         = 2  // Почти всё темнее порога Отсу уходит в чёрный (palBlack = 10) — буквы обретут нормальную толщину
	aaHighPad        = 18 // Сохраняет бледные штрихи логотипа грузовика (200..225) в светло-сером слоте
	paperSafePad2Bit = 16 // Отрезает только реальный фон бумаги (> white - 16), не съедая водяной знак

	// Границы отсечения чёрной и белой точек в 4-битном режиме.
	blackFloor4Bit   = 85
	paperSafePad4Bit = 18
)
