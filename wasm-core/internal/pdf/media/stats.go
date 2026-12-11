package media

// Stats собирает метрики работы конвейера сжатия растровых изображений.
type Stats struct {
	TotalFound     int   // Всего найдено растровых XObject Image в документе
	Compressed     int   // Успешно пережато в JPEG
	Resized        int   // Из них уменьшено по габаритам (downscaled)
	Skipped        int   // Пропущено (маски, слишком мелкие, неподдерживаемые и т.д.)
	SavedBytes     int64 // Суммарная экономия в байтах (только по уменьшившимся потокам)
	Errors         int   // Количество ошибок при декодировании или
	ScansOptimized int   // Из них оптимизировано как сканы (1-bit Gray / 2-bit Indexed)
}

// recordSuccess обновляет статистику после успешной замены потока изображения.
func (s *Stats) recordSuccess(oldSize, newSize int, wasResized bool) {
	s.Compressed++
	if wasResized {
		s.Resized++
	}
	if diff := int64(oldSize - newSize); diff > 0 {
		s.SavedBytes += diff
	}
}

// recordSkip увеличивает счётчик пропущенных изображений.
func (s *Stats) recordSkip() {
	s.Skipped++
}

// recordError увеличивает счётчик ошибок обработки.
func (s *Stats) recordError() {
	s.Errors++
}

func (s *Stats) recordScanSuccess(oldSize, newSize int, wasResized bool) {
	s.ScansOptimized++
	s.recordSuccess(oldSize, newSize, wasResized)
}
