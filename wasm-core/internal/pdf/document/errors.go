package document

import "errors"

var (
	ErrNilContext       = errors.New("pdf context is nil")
	ErrInvalidContents  = errors.New("invalid page contents reference")
	ErrDereferenceNames = errors.New("failed to dereference root names dictionary")
)
