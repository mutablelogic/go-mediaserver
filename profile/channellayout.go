package profile

import (
	"context"
	"slices"

	// Packages
	otel "github.com/mutablelogic/go-client/pkg/otel"
	gomedia "github.com/mutablelogic/go-media"
	profile "github.com/mutablelogic/go-media/profile"
	schema "github.com/mutablelogic/go-mediaserver/profile/schema"
	types "github.com/mutablelogic/go-server/pkg/types"
	attribute "go.opentelemetry.io/otel/attribute"
)

////////////////////////////////////////////////////////////////////////////////
// PUBLIC METHODS

// ListChannelLayouts returns the supported channel layouts which match the request, from
// its offset and up to its limit, and the count of all those which match.
func (manager *Manager) ListChannelLayouts(ctx context.Context, req schema.ChannelLayoutListRequest) (_ schema.ChannelLayoutList, err error) {
	ctx, endSpan := otel.StartSpan(manager.tracer, ctx, "ListChannelLayouts",
		attribute.String("arg.req", types.Stringify(req)),
	)
	defer func() { endSpan(err) }()

	// Keep those which match
	layouts := slices.DeleteFunc(profile.ListChannelLayouts(), func(l gomedia.ChannelLayout) bool {
		return !accepts(req.Name, l.Name) || !accepts(req.NumChannels, uint64(l.NumChannels))
	})

	// Return the page
	result := schema.ChannelLayoutList{ChannelLayoutListRequest: req, Count: uint64(len(layouts))}
	result.Body = page(layouts, &result.OffsetLimit, func(l gomedia.ChannelLayout) string { return l.Name })
	return result, nil
}

// GetChannelLayout returns a channel layout by its name, such as "5.1", or ErrNotFound
// when there's none.
func (manager *Manager) GetChannelLayout(ctx context.Context, name string) (_ *gomedia.ChannelLayout, err error) {
	ctx, endSpan := otel.StartSpan(manager.tracer, ctx, "GetChannelLayout",
		attribute.String("arg.name", name),
	)
	defer func() { endSpan(err) }()

	for _, layout := range profile.ListChannelLayouts() {
		if layout.Name == name {
			return types.Ptr(layout), nil
		}
	}
	return nil, gomedia.ErrNotFound.Withf("channel layout %q", name)
}
