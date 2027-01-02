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

// SampleFormatListRequest is which sample formats to list
type SampleFormatListRequest struct {
	types.OffsetLimit
	Name     *string `json:"name,omitempty" help:"Filter by sample format name." placeholder:"fltp" example:"fltp"`
	IsPlanar *bool   `json:"is_planar,omitempty" name:"planar" negatable:"" help:"Filter by whether planes are stored separately." example:"true"`
}

// SampleFormatList is a page of sample formats, and the count of all those which match
type SampleFormatList struct {
	SampleFormatListRequest
	Count uint64                 `json:"count" help:"Number of sample formats which match, before the offset and limit."`
	Body  []gomedia.SampleFormat `json:"body" help:"List of sample formats."`
}

////////////////////////////////////////////////////////////////////////////////
// PUBLIC METHODS

// Query returns the request as the query of a URL, without the values which
// aren't set
func (r SampleFormatListRequest) Query() url.Values {
	values := url.Values{}
	r.OffsetLimit.Query(values)
	if r.Name != nil {
		values.Set("name", types.Value(r.Name))
	}
	if r.IsPlanar != nil {
		values.Set("is_planar", strconv.FormatBool(types.Value(r.IsPlanar)))
	}
	return values
}
