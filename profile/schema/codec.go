package schema

import (
	"net/url"
	"strconv"

	// Packages
	gomedia "github.com/mutablelogic/go-media"
	types "github.com/mutablelogic/go-server/pkg/types"
)

////////////////////////////////////////////////////////////////////////////////
// TYPES

// CodecListRequest is which codecs to list. An encoder and a decoder can have
// the same name. Codecs have their options when the request has a name.
type CodecListRequest struct {
	types.OffsetLimit
	Name      *string            `json:"name,omitempty" help:"Filter by codec name, and include the options." placeholder:"aac" example:"aac"`
	Type      *gomedia.CodecType `json:"type,omitempty" help:"Filter by type: audio, video or subtitle." placeholder:"audio" example:"audio"`
	IsEncoder *bool              `json:"is_encoder,omitempty" name:"encoder" help:"Filter by whether the codec can encode." example:"true"`
	IsDecoder *bool              `json:"is_decoder,omitempty" name:"decoder" help:"Filter by whether the codec can decode." example:"true"`
	Hardware  *string            `json:"hardware,omitempty" help:"Filter by a type of device which the codec can use." placeholder:"cuda" example:"cuda"`
}

// CodecList is a page of codecs, and the count of all those which match
type CodecList struct {
	CodecListRequest
	Count uint64          `json:"count" help:"Number of codecs which match, before the offset and limit."`
	Body  []gomedia.Codec `json:"body" help:"List of codecs."`
}

////////////////////////////////////////////////////////////////////////////////
// PUBLIC METHODS

// Query returns the request as the query of a URL, without the values which
// aren't set
func (r CodecListRequest) Query() url.Values {
	values := url.Values{}
	r.OffsetLimit.Query(values)
	if r.Name != nil {
		values.Set("name", types.Value(r.Name))
	}
	if r.Type != nil {
		values.Set("type", r.Type.String())
	}
	if r.IsEncoder != nil {
		values.Set("is_encoder", strconv.FormatBool(types.Value(r.IsEncoder)))
	}
	if r.IsDecoder != nil {
		values.Set("is_decoder", strconv.FormatBool(types.Value(r.IsDecoder)))
	}
	if r.Hardware != nil {
		values.Set("hardware", types.Value(r.Hardware))
	}
	return values
}
