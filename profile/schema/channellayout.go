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

// ChannelLayoutListRequest is which channel layouts to list
type ChannelLayoutListRequest struct {
	types.OffsetLimit
	Name        *string `json:"name,omitempty" help:"Filter by channel layout name." placeholder:"5.1" example:"5.1"`
	NumChannels *uint64 `json:"num_channels,omitempty" help:"Filter by number of channels." placeholder:"6" example:"6"`
}

// ChannelLayoutList is a page of channel layouts, and the count of all those which match
type ChannelLayoutList struct {
	ChannelLayoutListRequest
	Count uint64                  `json:"count" help:"Number of channel layouts which match, before the offset and limit."`
	Body  []gomedia.ChannelLayout `json:"body" help:"List of channel layouts."`
}

////////////////////////////////////////////////////////////////////////////////
// PUBLIC METHODS

// Query returns the request as the query of a URL, without the values which
// aren't set
func (r ChannelLayoutListRequest) Query() url.Values {
	values := url.Values{}
	r.OffsetLimit.Query(values)
	if r.Name != nil {
		values.Set("name", types.Value(r.Name))
	}
	if r.NumChannels != nil {
		values.Set("num_channels", strconv.FormatUint(types.Value(r.NumChannels), 10))
	}
	return values
}
