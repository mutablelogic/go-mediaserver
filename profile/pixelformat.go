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

// ListPixelFormats returns the supported pixel formats which match the request, from
// its offset and up to its limit, and the count of all those which match.
func (manager *Manager) ListPixelFormats(ctx context.Context, req schema.PixelFormatListRequest) (_ schema.PixelFormatList, err error) {
	ctx, endSpan := otel.StartSpan(manager.tracer, ctx, "ListPixelFormats",
		attribute.String("arg.req", types.Stringify(req)),
	)
	defer func() { endSpan(err) }()

	// Keep those which match
	formats := slices.DeleteFunc(profile.ListPixelFormats(), func(f gomedia.PixelFormat) bool {
		return !accepts(req.Name, f.Name) || !accepts(req.NumPlanes, uint64(f.NumPlanes))
	})

	// Return the page
	result := schema.PixelFormatList{PixelFormatListRequest: req, Count: uint64(len(formats))}
	result.Body = page(formats, &result.OffsetLimit, func(f gomedia.PixelFormat) string { return f.Name })
	return result, nil
}

// GetPixelFormat returns a pixel format by its name, such as "yuv420p", or ErrNotFound
// when there's none.
func (manager *Manager) GetPixelFormat(ctx context.Context, name string) (_ *gomedia.PixelFormat, err error) {
	ctx, endSpan := otel.StartSpan(manager.tracer, ctx, "GetPixelFormat",
		attribute.String("arg.name", name),
	)
	defer func() { endSpan(err) }()

	for _, format := range profile.ListPixelFormats() {
		if format.Name == name {
			return types.Ptr(format), nil
		}
	}
	return nil, gomedia.ErrNotFound.Withf("pixel format %q", name)
}
