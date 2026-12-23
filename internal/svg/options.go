package svg

type ParseMode uint8

const (
	ParseIgnore ParseMode = iota
	ParseWarn
	ParseStrict
)

type Options struct {
	Mode           ParseMode
	OnWarning      func(error)
	CurveTolerance float64
	MaxPixels      uint64
}

func (o Options) withDefaults() Options {
	if o.CurveTolerance <= 0 {
		o.CurveTolerance = 0.6
	}
	if o.MaxPixels == 0 {
		o.MaxPixels = 16 * 1024 * 1024
	}
	return o
}
