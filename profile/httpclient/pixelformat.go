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

// ListPixelFormats returns the supported pixel formats which match the request,
// from its offset and up to its limit, and the count of all those which match.
func (c *Client) ListPixelFormats(ctx context.Context, req schema.PixelFormatListRequest) (*schema.PixelFormatList, error) {
	var response schema.PixelFormatList
	if err := c.DoWithContext(ctx, client.MethodGet, &response, client.OptPath("pixelformat"), client.OptQuery(req.Query())); err != nil {
		return nil, err
	}
	return &response, nil
}

// GetPixelFormat returns a pixel format by its name, such as "yuv420p", or a
// 404 error when there's none.
func (c *Client) GetPixelFormat(ctx context.Context, name string) (*gomedia.PixelFormat, error) {
	// Without a name, the path is the list's
	if name == "" {
		return nil, httpresponse.ErrBadRequest.With("no pixel format name")
	}
	var response gomedia.PixelFormat
	if err := c.DoWithContext(ctx, client.MethodGet, &response, client.OptPath("pixelformat", name)); err != nil {
		return nil, err
	}
	return &response, nil
}
