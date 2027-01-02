package schema

import (
	"net/url"
	"strconv"

	// Packages
	types "github.com/mutablelogic/go-server/pkg/types"
)

////////////////////////////////////////////////////////////////////////////////
// TYPES

// Hardware is a GPU, or other hardware, which can decode, filter or encode video. The
// same GPU is listed once for each type it has.
type Hardware struct {
	Type        string `json:"type" help:"How it's used, which a video profile's hardware can be." example:"cuda"`
	Device      string `json:"device,omitempty" help:"Which one it is of its type, such as a path, or a GPU's index, which a video profile's device can be." example:"0"`
	Description string `json:"description,omitempty" help:"Name of the GPU, or of its driver." example:"NVIDIA L4"`
	IsSoftware  bool   `json:"is_software,omitempty" help:"Whether it's a driver which uses the CPU instead of a GPU." example:"false"`
	IsDefault   bool   `json:"is_default,omitempty" help:"Whether it's the one which is used first, when no type is chosen." example:"true"`
}

// HardwareListRequest is which of the server's hardware to list
type HardwareListRequest struct {
	types.OffsetLimit
	Type      *string `json:"type,omitempty" help:"Filter by type." placeholder:"cuda" example:"cuda"`
	IsDefault *bool   `json:"is_default,omitempty" name:"default" help:"Filter by whether it's the default." example:"true"`
}

// HardwareList is a page of hardware, and the count of all which matches
type HardwareList struct {
	HardwareListRequest
	Count uint64     `json:"count" help:"Number which match, before the offset and limit."`
	Body  []Hardware `json:"body" help:"List of hardware."`
}

////////////////////////////////////////////////////////////////////////////////
// PUBLIC METHODS

// Query returns the request as the query of a URL, without the values which
// aren't set
func (r HardwareListRequest) Query() url.Values {
	values := url.Values{}
	r.OffsetLimit.Query(values)
	if r.Type != nil {
		values.Set("type", types.Value(r.Type))
	}
	if r.IsDefault != nil {
		values.Set("is_default", strconv.FormatBool(types.Value(r.IsDefault)))
	}
	return values
}
