package httpclient

import (
	"context"

	// Packages
	client "github.com/mutablelogic/go-client"
	gomedia "github.com/mutablelogic/go-media"
	schema "github.com/mutablelogic/go-mediaserver/profile/schema"
	httpresponse "github.com/mutablelogic/go-server/pkg/httpresponse"
)

///////////////////////////////////////////////////////////////////////////////
// PUBLIC METHODS

// ListChannelLayouts returns the supported channel layouts which match the request,
// from its offset and up to its limit, and the count of all those which match.
func (c *Client) ListChannelLayouts(ctx context.Context, req schema.ChannelLayoutListRequest) (*schema.ChannelLayoutList, error) {
	var response schema.ChannelLayoutList
	if err := c.DoWithContext(ctx, client.MethodGet, &response, client.OptPath("channellayout"), client.OptQuery(req.Query())); err != nil {
		return nil, err
	}
	return &response, nil
}

// GetChannelLayout returns a channel layout by its name, such as "5.1", or a
// 404 error when there's none.
func (c *Client) GetChannelLayout(ctx context.Context, name string) (*gomedia.ChannelLayout, error) {
	// Without a name, the path is the list's
	if name == "" {
		return nil, httpresponse.ErrBadRequest.With("no channel layout name")
	}
	var response gomedia.ChannelLayout
	if err := c.DoWithContext(ctx, client.MethodGet, &response, client.OptPath("channellayout", name)); err != nil {
		return nil, err
	}
	return &response, nil
}
