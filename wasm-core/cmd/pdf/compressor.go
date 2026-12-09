package main

import (
	"bytes"
	"context"

	"github.com/ioncode/inni-tools/internal/pdf/document"
	"github.com/ioncode/inni-tools/internal/pdf/fonts"
	"github.com/ioncode/inni-tools/internal/pdf/media"
	"github.com/pdfcpu/pdfcpu/pkg/api"
)

const (
	StageReading    = "reading"
	StageOptimizing = "optimizing"
	StagePacking    = "packing"
	StageDone       = "done"
)

type ProgressFunc func(stage string, percent int)

type CompressionReport struct {
	Pages       int
	TotalErrors int
	Document    document.Stats
	Fonts       fonts.Stats
	Media       media.Stats
}

func compressPDF(
	ctx context.Context,
	input []byte,
	mode string,
	onProgress ProgressFunc,
) (compressed []byte, report CompressionReport, err error) {
	if len(input) == 0 {
		return nil, report, ErrEmptyInput
	}

	conf, err := configureByMode(mode)
	if err != nil {
		return nil, report, err
	}

	onProgress(StageReading, 30)
	pdfCtx, err := api.ReadContext(ctx, bytes.NewReader(input), conf)
	if err != nil {
		return nil, report, err
	}

	onProgress(StageOptimizing, 45)
	if err := api.ValidateContext(ctx, pdfCtx); err != nil {
		return nil, report, err
	}

	report.Pages = pdfCtx.PageCount
	prof := getProfile(mode)

	onProgress(StageOptimizing, 55)
	report.Media = media.Compress(pdfCtx, prof.Media)

	onProgress(StageOptimizing, 62)
	report.Fonts = fonts.Optimize(pdfCtx, prof.Fonts)

	onProgress(StageOptimizing, 70)
	report.Document = document.Optimize(pdfCtx, prof.Document)

	onProgress(StageOptimizing, 78)
	if err := api.OptimizeContext(ctx, pdfCtx); err != nil {
		return nil, report, err
	}

	report.TotalErrors = report.Document.Errors + report.Fonts.Errors + report.Media.Errors

	onProgress(StagePacking, 85)
	var outBuf bytes.Buffer
	if err := api.WriteContext(ctx, pdfCtx, &outBuf); err != nil {
		return nil, report, err
	}

	return outBuf.Bytes(), report, nil
}
