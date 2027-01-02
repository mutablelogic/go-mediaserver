package profile

import (
	"sync/atomic"
)

///////////////////////////////////////////////////////////////////////////////
// TYPES

// Manager lists the capabilities which a profile can use, such as pixel
// formats, and keeps saved profiles
type Manager struct {
	*opts
	running atomic.Bool // While Run runs
}

///////////////////////////////////////////////////////////////////////////////
// LIFECYCLE

// Create a profile manager
func New(opt ...Opt) (*Manager, error) {
	o, err := applyOpts(opt...)
	if err != nil {
		return nil, err
	}
	return &Manager{
		opts: o,
	}, nil
}
