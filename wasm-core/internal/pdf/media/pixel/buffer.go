package pixel

// HasEnoughBytes безопасно проверяет, что в буфере длиной dataLen достаточно байтов
// для хранения изображения размером width x height с заданным числом каналов на пиксель.
// Расчёт ведётся в int64, чтобы исключить целочисленное переполнение на 32-битных платформах (включая wasm32).
func HasEnoughBytes(dataLen, width, height, channels int) bool {
	if dataLen < 0 || width <= 0 || height <= 0 || channels <= 0 {
		return false
	}

	required := int64(width) * int64(height) * int64(channels)
	return int64(dataLen) >= required
}
