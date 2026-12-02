package document

import "github.com/pdfcpu/pdfcpu/pkg/pdfcpu/model"

const (
	typePage    = "Page"
	subtypeForm = "Form"

	keyThumb          = "Thumb"
	keyMetadata       = "Metadata"
	keyNames          = "Names"
	keyEmbeddedFiles  = "EmbeddedFiles"
	keyAssocFiles     = "AF"
	keyPieceInfo      = "PieceInfo"
	keyStructTreeRoot = "StructTreeRoot"
	keyContents       = "Contents"
)

type Options struct {
	RemoveThumbnails  bool
	RemoveMetadata    bool
	RemoveAttachments bool
	RemovePrivateData bool
	RecompressStreams bool
}

type Stats struct {
	ThumbnailsRemoved  int
	MetadataRemoved    bool
	AttachmentsRemoved int
	PrivateDataRemoved int
	StreamsSavedBytes  int64
	Errors             int
}

func Optimize(ctx *model.Context, opts Options) Stats {
	var stats Stats
	if ctx == nil {
		stats.Errors++
		return stats
	}

	if opts.RemoveThumbnails {
		stats.ThumbnailsRemoved = stripPageThumbnails(ctx)
	}
	if opts.RemoveMetadata {
		stats.MetadataRemoved = stripRootMetadata(ctx)
	}
	if opts.RemoveAttachments {
		removed, errCount := stripEmbeddedFiles(ctx)
		stats.AttachmentsRemoved = removed
		stats.Errors += errCount
	}
	if opts.RemovePrivateData {
		stats.PrivateDataRemoved = stripPrivateData(ctx)
	}
	if opts.RecompressStreams {
		saved, errCount := recompressAllVectorStreams(ctx)
		stats.StreamsSavedBytes = saved
		stats.Errors += errCount
	}
	return stats
}
