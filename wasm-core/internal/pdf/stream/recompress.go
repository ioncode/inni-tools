package stream

import (
	"bytes"
	"compress/zlib"
	"errors"

	"github.com/pdfcpu/pdfcpu/pkg/filter"
	"github.com/pdfcpu/pdfcpu/pkg/pdfcpu/model"
	"github.com/pdfcpu/pdfcpu/pkg/pdfcpu/types"
)

const (
	keyFilter      = "Filter"
	keyDecodeParms = "DecodeParms"
	keyLength      = "Length"
)

var (
	ErrNilContext   = errors.New("pdf context is nil")
	ErrNotStream    = errors.New("object is not a valid stream")
	ErrDecodeStream = errors.New("failed to decode stream")
)

func RecompressFlate(ctx *model.Context, ref types.IndirectRef) (savedBytes int64, err error) {
	if ctx == nil {
		return 0, ErrNilContext
	}

	sd, _, err := ctx.DereferenceStreamDict(ref)
	if err != nil || sd == nil {
		return 0, ErrNotStream
	}

	if len(sd.FilterPipeline) > 0 {
		if len(sd.FilterPipeline) != 1 || sd.FilterPipeline[0].Name != filter.Flate {
			return 0, nil
		}
		if _, hasParms := sd.Find(keyDecodeParms); hasParms {
			return 0, nil
		}
	}

	if err := sd.Decode(); err != nil {
		return 0, ErrDecodeStream
	}
	if len(sd.Content) == 0 {
		return 0, nil
	}

	var buf bytes.Buffer
	zw, err := zlib.NewWriterLevel(&buf, zlib.BestCompression)
	if err != nil {
		return 0, err
	}
	if _, err := zw.Write(sd.Content); err != nil {
		_ = zw.Close()
		return 0, err
	}
	if err := zw.Close(); err != nil {
		return 0, err
	}

	origLen := int64(len(sd.Raw))
	newLen := int64(buf.Len())
	if origLen > 0 && newLen >= origLen {
		return 0, nil
	}

	rawBytes := buf.Bytes()
	sd.Raw = rawBytes
	sd.Content = nil
	sd.StreamOffset = 0
	sd.StreamLengthObjNr = nil
	sd.FilterPipeline = nil
	streamLen := int64(len(rawBytes))
	sd.StreamLength = &streamLen
	sd.InsertInt(keyLength, len(rawBytes))

	if entry, ok := ctx.XRefTable.Table[ref.ObjectNumber.Value()]; ok && entry != nil {
		entry.Object = *sd
	}

	if origLen > 0 {
		return origLen - newLen, nil
	}
	return 0, nil
}
