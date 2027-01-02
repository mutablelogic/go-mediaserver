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

// PixelFormatListRequest is which pixel formats to list
type PixelFormatListRequest struct {
	types.OffsetLimit
	Name      *string `json:"name,omitempty" help:"Filter by pixel format name." placeholder:"yuv420p" example:"yuv420p"`
	NumPlanes *uint64 `json:"num_planes,omitempty" help:"Filter by number of planes." placeholder:"3" example:"3"`
}

// PixelFormatList is a page of pixel formats, and the count of all those which match
type PixelFormatList struct {
	PixelFormatListRequest
	Count uint64                `json:"count" help:"Number of pixel formats which match, before the offset and limit."`
	Body  []gomedia.PixelFormat `json:"body" help:"List of pixel formats."`
}

////////////////////////////////////////////////////////////////////////////////
// PUBLIC METHODS

// Query returns the request as the query of a URL, without the values which
// aren't set
func (r PixelFormatListRequest) Query() url.Values {
	values := url.Values{}
	r.OffsetLimit.Query(values)
	if r.Name != nil {
		values.Set("name", types.Value(r.Name))
	}
	if r.NumPlanes != nil {
		values.Set("num_planes", strconv.FormatUint(types.Value(r.NumPlanes), 10))
	}
	return values
}
