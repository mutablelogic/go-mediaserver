package profile

import (
	"sync/atomic"
)

///////////////////////////////////////////////////////////////////////////////
// TYPES

// Manager runs requests as tasks, with the engines which have their models,
// which it loads, and keeps loaded until it's closed. Models are pulled into
// its cache.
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
