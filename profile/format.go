package profile

import (
	"context"
	"strings"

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

// ListFormats returns the file formats which match the request, from its offset and
// up to its limit, and the count of all those which match. They have their codecs
// and options when the request has a name, such as "mp4", which can be both a format
// which can be read and one which can be written.
func (manager *Manager) ListFormats(ctx context.Context, req schema.FormatListRequest) (_ schema.FormatList, err error) {
	ctx, endSpan := otel.StartSpan(manager.tracer, ctx, "ListFormats",
		attribute.String("arg.req", types.Stringify(req)),
	)
	defer func() { endSpan(err) }()

	// An extension can have its dot
	var ext *string
	if req.Ext != nil {
		ext = types.Ptr(strings.TrimPrefix(*req.Ext, "."))
	}

	// Keep those which match
	formats := make([]gomedia.Format, 0, 1024)
	for _, format := range profile.ListFormats() {
		if !acceptsName(req.Name, format.Name) || !acceptsName(ext, format.Ext) {
			continue
		}
		if !accepts(req.IsInput, format.IsInput) || !accepts(req.IsOutput, format.IsOutput) {
			continue
		}
		if req.Name == nil {
			format.Opts, format.Audio, format.Video, format.Subtitle = nil, nil, nil, nil
		}
		formats = append(formats, *format)
	}

	// Return the page
	result := schema.FormatList{FormatListRequest: req, Count: uint64(len(formats))}
	result.Body = page(formats, &result.OffsetLimit, func(f gomedia.Format) string { return f.Name })
	return result, nil
}

////////////////////////////////////////////////////////////////////////////////
// PRIVATE METHODS

// acceptsName returns whether a filter is for names, such as "mov,mp4,m4a", or for
// one of them, in any case, or isn't set. An empty filter isn't for any.
func acceptsName(filter *string, names string) bool {
	if filter == nil {
		return true
	} else if *filter == "" {
		return false
	} else if *filter == names {
		return true
	}
	for name := range strings.SplitSeq(names, ",") {
		if strings.EqualFold(name, *filter) {
			return true
		}
	}
	return false
}
