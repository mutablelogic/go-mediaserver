package profile

import (
	"context"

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

	formats := profile.ListPixelFormats(req.PixelFormatListRequest)
	total := uint64(len(formats))

	// Set the result header
	result := schema.PixelFormatList{PixelFormatListRequest: req, Count: total}
	result.OffsetLimit.Clamp(total)

	// Clamp has limited it to the formats after the offset
	start, end := min(result.Offset, total), total
	if result.Limit != nil {
		end = start + types.Value(result.Limit)
	}
	result.Body = formats[start:end]

	// Return success
	return result, nil
}

// GetPixelFormat returns a pixel format by its name, such as "yuv420p", or ErrNotFound
// when there's none.
func (manager *Manager) GetPixelFormat(ctx context.Context, name string) (_ *profile.PixelFormat, err error) {
	ctx, endSpan := otel.StartSpan(manager.tracer, ctx, "GetPixelFormat",
		attribute.String("arg.name", name),
	)
	defer func() { endSpan(err) }()

	formats := profile.ListPixelFormats(profile.PixelFormatListRequest{Name: types.Ptr(name)})
	if len(formats) == 0 {
		return nil, gomedia.ErrNotFound.Withf("pixel format %q not found", name)
	}
	return types.Ptr(formats[0]), nil
}
