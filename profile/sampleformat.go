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

// ListSampleFormats returns the supported sample formats which match the request, from
// its offset and up to its limit, and the count of all those which match.
func (manager *Manager) ListSampleFormats(ctx context.Context, req schema.SampleFormatListRequest) (_ schema.SampleFormatList, err error) {
	ctx, endSpan := otel.StartSpan(manager.tracer, ctx, "ListSampleFormats",
		attribute.String("arg.req", types.Stringify(req)),
	)
	defer func() { endSpan(err) }()

	// Keep those which match
	formats := slices.DeleteFunc(profile.ListSampleFormats(), func(f gomedia.SampleFormat) bool {
		return !accepts(req.Name, f.Name) || !accepts(req.IsPlanar, f.IsPlanar)
	})

	// Return the page
	result := schema.SampleFormatList{SampleFormatListRequest: req, Count: uint64(len(formats))}
	result.Body = page(formats, &result.OffsetLimit, func(f gomedia.SampleFormat) string { return f.Name })
	return result, nil
}

// GetSampleFormat returns a sample format by its name, such as "fltp", or ErrNotFound
// when there's none.
func (manager *Manager) GetSampleFormat(ctx context.Context, name string) (_ *gomedia.SampleFormat, err error) {
	ctx, endSpan := otel.StartSpan(manager.tracer, ctx, "GetSampleFormat",
		attribute.String("arg.name", name),
	)
	defer func() { endSpan(err) }()

	for _, format := range profile.ListSampleFormats() {
		if format.Name == name {
			return types.Ptr(format), nil
		}
	}
	return nil, gomedia.ErrNotFound.Withf("sample format %q", name)
}
