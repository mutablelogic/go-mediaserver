package httpclient

import (
	"context"

	// Packages
	client "github.com/mutablelogic/go-client"
	schema "github.com/mutablelogic/go-mediaserver/profile/schema"
)

///////////////////////////////////////////////////////////////////////////////
// PUBLIC METHODS

// ListDevices returns the server's devices which match the request, from its
// offset and up to its limit, and the count of all those which match.
func (c *Client) ListDevices(ctx context.Context, req schema.DeviceListRequest) (*schema.DeviceList, error) {
	var response schema.DeviceList
	if err := c.DoWithContext(ctx, client.MethodGet, &response, client.OptPath("device"), client.OptQuery(req.Query())); err != nil {
		return nil, err
	}
	return &response, nil
}
