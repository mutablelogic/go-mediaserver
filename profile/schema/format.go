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

// FormatListRequest is which file formats to list. A format which can be read and
// one which can be written can have the same name. Formats have their codecs and
// options when the request has a name.
type FormatListRequest struct {
	types.OffsetLimit
	Name     *string `json:"name,omitempty" help:"Filter by format name, and include the codecs and options." placeholder:"mp4" example:"mp4"`
	Ext      *string `json:"ext,omitempty" help:"Filter by file extension." placeholder:"mp4" example:"mp4"`
	IsInput  *bool   `json:"is_input,omitempty" name:"input" help:"Filter by whether the format can be read." example:"true"`
	IsOutput *bool   `json:"is_output,omitempty" name:"output" help:"Filter by whether the format can be written." example:"true"`
}

// FormatList is a page of file formats, and the count of all those which match
type FormatList struct {
	FormatListRequest
	Count uint64           `json:"count" help:"Number of formats which match, before the offset and limit."`
	Body  []gomedia.Format `json:"body" help:"List of formats."`
}

////////////////////////////////////////////////////////////////////////////////
// PUBLIC METHODS

// Query returns the request as the query of a URL, without the values which
// aren't set
func (r FormatListRequest) Query() url.Values {
	values := url.Values{}
	r.OffsetLimit.Query(values)
	if r.Name != nil {
		values.Set("name", types.Value(r.Name))
	}
	if r.Ext != nil {
		values.Set("ext", types.Value(r.Ext))
	}
	if r.IsInput != nil {
		values.Set("is_input", strconv.FormatBool(types.Value(r.IsInput)))
	}
	if r.IsOutput != nil {
		values.Set("is_output", strconv.FormatBool(types.Value(r.IsOutput)))
	}
	return values
}
