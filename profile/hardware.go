package profile

import (
	"context"
	"slices"

	// Packages
	otel "github.com/mutablelogic/go-client/pkg/otel"
	hardware "github.com/mutablelogic/go-media/hardware"
	schema "github.com/mutablelogic/go-mediaserver/profile/schema"
	types "github.com/mutablelogic/go-server/pkg/types"
	attribute "go.opentelemetry.io/otel/attribute"
)

////////////////////////////////////////////////////////////////////////////////
// PUBLIC METHODS

// ListHardware returns the GPUs and other hardware of the server which match the
// request, from its offset and up to its limit, and the count of all which match. It's
// detected the first time, which can take a few seconds, and then remembered.
func (manager *Manager) ListHardware(ctx context.Context, req schema.HardwareListRequest) (_ schema.HardwareList, err error) {
	ctx, endSpan := otel.StartSpan(manager.tracer, ctx, "ListHardware",
		attribute.String("arg.req", types.Stringify(req)),
	)
	defer func() { endSpan(err) }()

	// Keep what matches, of a copy
	list := slices.DeleteFunc(hardwareList(manager.hardware(), hardware.Preferred()), func(h schema.Hardware) bool {
		return !accepts(req.Type, h.Type) || !accepts(req.IsDefault, h.IsDefault)
	})

	// Return the page
	result := schema.HardwareList{HardwareListRequest: req, Count: uint64(len(list))}
	result.Body = page(list, &result.OffsetLimit, func(h schema.Hardware) string { return h.Type })
	return result, nil
}

////////////////////////////////////////////////////////////////////////////////
// PRIVATE METHODS

// hardwareList returns the detected hardware. The default is the one which
// hardware.Default opens: the first which isn't software, of the first of the preferred
// types which has one.
func hardwareList(infos []hardware.Info, preferred []hardware.Type) []schema.Hardware {
	result := make([]schema.Hardware, 0, len(infos))
	for _, info := range infos {
		result = append(result, schema.Hardware{
			Type:        info.Type.String(),
			Device:      info.Device,
			Description: info.Description,
			IsSoftware:  info.Software,
		})
	}
	for _, t := range preferred {
		if i := slices.IndexFunc(infos, func(info hardware.Info) bool { return info.Type == t && !info.Software }); i >= 0 {
			result[i].IsDefault = true
			break
		}
	}
	return result
}
