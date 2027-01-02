package profile

import (
	"sync"
	"time"

	// Packages
	gomedia "github.com/mutablelogic/go-media"
	hardware "github.com/mutablelogic/go-media/hardware"
)

// HardwareList returns the detected hardware, with the default of the preferred types
var HardwareList = hardwareList

// WithHardware detects the hardware with a function
func WithHardware(fn func() []hardware.Info) Opt {
	return func(o *opts) error {
		o.hardware = sync.OnceValue(fn)
		return nil
	}
}

// WithDevices lists the devices with a function, and looks for their changes at
// the interval
func WithDevices(fn func() []gomedia.Device, interval time.Duration) Opt {
	return func(o *opts) error {
		o.devices, o.interval = fn, interval
		return nil
	}
}
