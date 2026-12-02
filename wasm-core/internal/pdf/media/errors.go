package media

import (
	"errors"
	"fmt"
)

var (
	ErrNilContext            = errors.New("pdf context is nil")
	ErrDecodeStream          = errors.New("decode image stream failed")
	ErrUnsupportedColorSpace = errors.New("unsupported image color space")
	ErrUnsupportedBitDepth   = errors.New("unsupported bits per component")
	ErrCorruptedImageData    = errors.New("corrupted raw pixel buffer")
	ErrEncodeJPEG            = errors.New("jpeg encode failed")
)

func wrapImageError(sentinel error, objNr int, cause error) error {
	if cause == nil {
		return fmt.Errorf("image object %d: %w", objNr, sentinel)
	}
	return fmt.Errorf("image object %d: %w: %v", objNr, sentinel, cause)
}
