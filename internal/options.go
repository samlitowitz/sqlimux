package internal

type options struct {
	haltOnFailure bool
}

type Option interface {
	apply(*options)
}

type haltOnFailureOption bool

func (opt haltOnFailureOption) apply(opts *options) {
	opts.haltOnFailure = bool(opt)
}

func WithHaltOnFailure(halt bool) Option {
	return haltOnFailureOption(halt)
}
