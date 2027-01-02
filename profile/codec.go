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

// ListCodecs returns the encoders and decoders which match the request, from its
// offset and up to its limit, and the count of all those which match. They have
// their options when the request has a name, such as "aac", which can be both an
// encoder and a decoder.
func (manager *Manager) ListCodecs(ctx context.Context, req schema.CodecListRequest) (_ schema.CodecList, err error) {
	ctx, endSpan := otel.StartSpan(manager.tracer, ctx, "ListCodecs",
		attribute.String("arg.req", types.Stringify(req)),
	)
	defer func() { endSpan(err) }()

	// Keep those which match
	codecs := make([]gomedia.Codec, 0, 1024)
	for _, codec := range profile.ListCodecs() {
		if !accepts(req.Name, codec.Name) || !accepts(req.Type, codec.Type) {
			continue
		}
		if !accepts(req.IsEncoder, codec.IsEncoder) || !accepts(req.IsDecoder, codec.IsDecoder) {
			continue
		}
		if req.Hardware != nil && !slices.Contains(codec.Hardware, *req.Hardware) {
			continue
		}
		if req.Name == nil {
			codec.Opts = nil
		}
		codecs = append(codecs, codec.Codec)
	}

	// Return the page
	result := schema.CodecList{CodecListRequest: req, Count: uint64(len(codecs))}
	result.Body = page(codecs, &result.OffsetLimit, func(c gomedia.Codec) string { return c.Name })
	return result, nil
}
