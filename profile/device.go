package profile

import (
	"context"
	"encoding/json"
	"log/slog"
	"reflect"
	"slices"
	"strings"
	"sync"
	"time"

	// Packages
	otel "github.com/mutablelogic/go-client/pkg/otel"
	gomedia "github.com/mutablelogic/go-media"
	schema "github.com/mutablelogic/go-mediaserver/profile/schema"
	changes "github.com/mutablelogic/go-server/broadcaster/schema"
	types "github.com/mutablelogic/go-server/pkg/types"
	attribute "go.opentelemetry.io/otel/attribute"
)

////////////////////////////////////////////////////////////////////////////////
// GLOBALS

// devicesInterval is how often Run looks for changes of the devices
const devicesInterval = 2 * time.Second

// devicesMu is held while the devices are listed. On macOS they're read from
// FFmpeg's log, which is one for the process, so two at once would mix them.
var devicesMu sync.Mutex

////////////////////////////////////////////////////////////////////////////////
// PUBLIC METHODS

// ListDevices returns the cameras, microphones, screens and other devices of the
// server which match the request, from its offset and up to its limit, and the count
// of all those which match. They're those which there are when it's called.
func (manager *Manager) ListDevices(ctx context.Context, req schema.DeviceListRequest) (_ schema.DeviceList, err error) {
	ctx, endSpan := otel.StartSpan(manager.tracer, ctx, "ListDevices",
		attribute.String("arg.req", types.Stringify(req)),
	)
	defer func() { endSpan(err) }()

	// Keep those which match
	devices := slices.DeleteFunc(manager.listDevices(), func(d gomedia.Device) bool {
		if !accepts(req.Name, d.Name) || !accepts(req.Format, d.Format) {
			return true
		}
		if !accepts(req.IsInput, d.IsInput) || !accepts(req.IsOutput, d.IsOutput) {
			return true
		}
		return req.Type != nil && !slices.Contains(d.MediaTypes, req.Type.String())
	})

	// Return the page
	result := schema.DeviceList{DeviceListRequest: req, Count: uint64(len(devices))}
	result.Body = page(devices, &result.OffsetLimit, func(d gomedia.Device) string { return d.Name })
	return result, nil
}

////////////////////////////////////////////////////////////////////////////////
// PRIVATE METHODS

// listDevices returns the server's devices
func (manager *Manager) listDevices() []gomedia.Device {
	devicesMu.Lock()
	defer devicesMu.Unlock()
	return manager.devices()
}

// watchDevices publishes the changes of the devices, from when it's called until
// the context is cancelled
func (manager *Manager) watchDevices(ctx context.Context, logger *slog.Logger) {
	ticker := time.NewTicker(manager.interval)
	defer ticker.Stop()
	devices := manager.listDevices()
	for {
		select {
		case <-ctx.Done():
			return
		case <-ticker.C:
			next := manager.listDevices()
			for _, change := range deviceChanges(devices, next) {
				logger.DebugContext(ctx, "device changed", "action", change.Action, "name", change.Row)
				manager.broadcaster.Publish(change)
			}
			devices = next
		}
	}
}

// deviceKey is what a device is, whatever its index, which changes as others are
// removed, and whether it's the default
type deviceKey struct {
	format, name, types string
	input, output       bool
	n                   int // Which it is of those which are otherwise the same
}

// deviceKeys returns the devices by what they are, and their keys in order
func deviceKeys(devices []gomedia.Device) (map[deviceKey]gomedia.Device, []deviceKey) {
	result, keys := make(map[deviceKey]gomedia.Device, len(devices)), make([]deviceKey, 0, len(devices))
	for _, device := range devices {
		key := deviceKey{
			format: device.Format,
			name:   device.Name,
			types:  strings.Join(device.MediaTypes, ","),
			input:  device.IsInput,
			output: device.IsOutput,
		}
		for _, exists := result[key]; exists; _, exists = result[key] {
			key.n++
		}
		result[key] = device
		keys = append(keys, key)
	}
	return result, keys
}

// deviceChanges returns the changes from the devices which there were to those which
// there are: those removed, and then those added, or whose index, default or
// description changed
func deviceChanges(before, after []gomedia.Device) []changes.Change {
	var result []changes.Change
	change := func(action changes.ChangeAction, device gomedia.Device) {
		// A device is always valid as JSON
		data, _ := json.Marshal(device)
		result = append(result, changes.Change{
			Action: action,
			Schema: schema.SchemaName,
			Table:  schema.DeviceTable,
			Row:    device.Name,
			Data:   data,
		})
	}
	was, wasKeys := deviceKeys(before)
	is, isKeys := deviceKeys(after)
	for _, key := range wasKeys {
		if _, exists := is[key]; !exists {
			change(changes.ChangeDelete, was[key])
		}
	}
	for _, key := range isKeys {
		if device, exists := was[key]; !exists {
			change(changes.ChangeCreate, is[key])
		} else if !reflect.DeepEqual(device, is[key]) {
			change(changes.ChangeUpdate, is[key])
		}
	}
	return result
}
