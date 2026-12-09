package pixel

// ColorSpace представляет нормализованное базовое цветовое пространство PDF-потока.
type ColorSpace string

const (
	SpaceRGB     ColorSpace = "DeviceRGB"
	SpaceGray    ColorSpace = "DeviceGray"
	SpaceCMYK    ColorSpace = "DeviceCMYK"
	SpaceIndexed ColorSpace = "Indexed"
)
