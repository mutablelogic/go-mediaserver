package httpclient

import (
	"context"

	// Packages
	client "github.com/mutablelogic/go-client"
	schema "github.com/mutablelogic/go-mediaserver/profile/schema"
)

///////////////////////////////////////////////////////////////////////////////
// PUBLIC METHODS

// ListHardware returns the server's GPUs and other hardware which match the request,
// from its offset and up to its limit, and the count of all which match.
func (c *Client) ListHardware(ctx context.Context, req schema.HardwareListRequest) (*schema.HardwareList, error) {
	var response schema.HardwareList
	if err := c.DoWithContext(ctx, client.MethodGet, &response, client.OptPath("hardware"), client.OptQuery(req.Query())); err != nil {
		return nil, err
	}
	return &response, nil
}
