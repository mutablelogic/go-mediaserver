package profile

import (
	"sync"
	"time"

	// Packages
	gomedia "github.com/mutablelogic/go-media"
	hardware "github.com/mutablelogic/go-media/hardware"
	profile "github.com/mutablelogic/go-media/profile"
	store "github.com/mutablelogic/go-mediaserver/profile/store"
	broadcaster "github.com/mutablelogic/go-server/broadcaster"
	trace "go.opentelemetry.io/otel/trace"
)

///////////////////////////////////////////////////////////////////////////////
// TYPES

// Opt is an option for the manager
type Opt func(*opts) error

type opts struct {
	tracer      trace.Tracer
	broadcaster *broadcaster.Broadcaster
	store       store.Store             // Or nil, when there are no saved profiles
	devices     func() []gomedia.Device // Lists the server's devices
	hardware    func() []hardware.Info  // Detects the server's hardware, once
	interval    time.Duration           // How often Run looks for changes of the devices
}

///////////////////////////////////////////////////////////////////////////////
// LIFECYCLE

func applyOpts(opt ...Opt) (*opts, error) {
	o := &opts{devices: profile.ListDevices, hardware: sync.OnceValue(hardware.Devices), interval: devicesInterval}
	for _, fn := range opt {
		if err := fn(o); err != nil {
			return nil, err
		}
	}
	return o, nil
}

///////////////////////////////////////////////////////////////////////////////
// PUBLIC METHODS

// WithTracer sets the OTEL tracer, or nil
func WithTracer(tracer trace.Tracer) Opt {
	return func(o *opts) error {
		o.tracer = tracer
		return nil
	}
}

// WithBroadcaster sets the broadcaster which Run publishes changes to, such as
// a device which is plugged in, or removed. Its owner runs it, and serves it.
// Without one, changes aren't published.
func WithBroadcaster(b *broadcaster.Broadcaster) Opt {
	return func(o *opts) error {
		if b == nil {
			return gomedia.ErrBadParameter.With("missing broadcaster")
		}
		o.broadcaster = b
		return nil
	}
}

// WithStore sets the store of saved profiles. Its owner closes it, once the manager
// isn't used any more, and gives it the broadcaster, as the store publishes changes to
// profiles. Without one, the methods for saved profiles return ErrNotImplemented.
func WithStore(s store.Store) Opt {
	return func(o *opts) error {
		if s == nil {
			return gomedia.ErrBadParameter.With("missing store")
		}
		o.store = s
		return nil
	}
}
