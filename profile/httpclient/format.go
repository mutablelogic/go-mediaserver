package httpclient

import (
	"context"

	// Packages
	client "github.com/mutablelogic/go-client"
	schema "github.com/mutablelogic/go-mediaserver/profile/schema"
)

///////////////////////////////////////////////////////////////////////////////
// PUBLIC METHODS

// ListFormats returns the file formats which match the request,
// from its offset and up to its limit, and the count of all those which match. They
// have their codecs and options when the request has a name.
func (c *Client) ListFormats(ctx context.Context, req schema.FormatListRequest) (*schema.FormatList, error) {
	var response schema.FormatList
	if err := c.DoWithContext(ctx, client.MethodGet, &response, client.OptPath("format"), client.OptQuery(req.Query())); err != nil {
		return nil, err
	}
	return &response, nil
}
