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

// ListSampleFormats returns the supported sample formats which match the request,
// from its offset and up to its limit, and the count of all those which match.
func (c *Client) ListSampleFormats(ctx context.Context, req schema.SampleFormatListRequest) (*schema.SampleFormatList, error) {
	var response schema.SampleFormatList
	if err := c.DoWithContext(ctx, client.MethodGet, &response, client.OptPath("sampleformat"), client.OptQuery(req.Query())); err != nil {
		return nil, err
	}
	return &response, nil
}

// GetSampleFormat returns a sample format by its name, such as "fltp", or a
// 404 error when there's none.
func (c *Client) GetSampleFormat(ctx context.Context, name string) (*gomedia.SampleFormat, error) {
	// Without a name, the path is the list's
	if name == "" {
		return nil, httpresponse.ErrBadRequest.With("no sample format name")
	}
	var response gomedia.SampleFormat
	if err := c.DoWithContext(ctx, client.MethodGet, &response, client.OptPath("sampleformat", name)); err != nil {
		return nil, err
	}
	return &response, nil
}
