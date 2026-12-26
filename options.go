package koanf

// options contains options to modify the behavior of Koanf.Load.
type options struct {
	merge func(a, b map[string]any) error
}

// newOptions creates a new options instance.
func newOptions(opts []Option) *options {
	o := new(options)
	o.apply(opts)
	return o
}

// Option is a generic type used to modify the behavior of Koanf.Load.
type Option func(*options)

// apply the given options.
func (o *options) apply(opts []Option) {
	for _, opt := range opts {
		opt(o)
	}
}

// WithMergeFunc is an option to modify the merge behavior of Koanf.Load.
// If unset, the default merge function is used.
//
// After parsing, Load passes the incoming configuration as src and a copy
// of the current configuration as dest. Update the entries in dest directly.
// Assigning a new map to dest only changes the local variable.
func WithMergeFunc(merge func(src, dest map[string]any) error) Option {
	return func(o *options) {
		o.merge = merge
	}
}
