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

// DeviceListRequest is which of the server's devices to list
type DeviceListRequest struct {
	types.OffsetLimit
	Name     *string            `json:"name,omitempty" help:"Filter by device name." example:"Built-in Microphone"`
	Format   *string            `json:"format,omitempty" help:"Filter by device format (driver) name." placeholder:"avfoundation" example:"avfoundation"`
	Type     *gomedia.CodecType `json:"type,omitempty" help:"Filter by type: audio or video." placeholder:"audio" example:"audio"`
	IsInput  *bool              `json:"is_input,omitempty" name:"input" help:"Filter by whether the device can be captured from." example:"true"`
	IsOutput *bool              `json:"is_output,omitempty" name:"output" help:"Filter by whether the device can be played on." example:"true"`
}

// DeviceList is a page of devices, and the count of all those which match
type DeviceList struct {
	DeviceListRequest
	Count uint64           `json:"count" help:"Number of devices which match, before the offset and limit."`
	Body  []gomedia.Device `json:"body" help:"List of devices."`
}

////////////////////////////////////////////////////////////////////////////////
// PUBLIC METHODS

// Query returns the request as the query of a URL, without the values which
// aren't set
func (r DeviceListRequest) Query() url.Values {
	values := url.Values{}
	r.OffsetLimit.Query(values)
	if r.Name != nil {
		values.Set("name", types.Value(r.Name))
	}
	if r.Format != nil {
		values.Set("format", types.Value(r.Format))
	}
	if r.Type != nil {
		values.Set("type", r.Type.String())
	}
	if r.IsInput != nil {
		values.Set("is_input", strconv.FormatBool(types.Value(r.IsInput)))
	}
	if r.IsOutput != nil {
		values.Set("is_output", strconv.FormatBool(types.Value(r.IsOutput)))
	}
	return values
}
