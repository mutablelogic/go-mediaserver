package profile

import (
	"time"

	// Packages
	gomedia "github.com/mutablelogic/go-media"
)

// WithDevices lists the devices with a function, and looks for their changes at
// the interval
func WithDevices(fn func() []gomedia.Device, interval time.Duration) Opt {
	return func(o *opts) error {
		o.devices, o.interval = fn, interval
		return nil
	}
}
