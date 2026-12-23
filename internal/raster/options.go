package raster

import "image/color"

type FitMode uint8

const (
	FitContain FitMode = iota
	FitCover
	FitStretch
)

type Options struct {
	Width      int
	Height     int
	Fit        FitMode
	Background color.Color
	MaxPixels  uint64
}

func (o Options) withDefaults() Options {
	if o.Fit > FitStretch {
		o.Fit = FitContain
	}
	if o.MaxPixels == 0 {
		o.MaxPixels = 16 * 1024 * 1024
	}
	return o
}
