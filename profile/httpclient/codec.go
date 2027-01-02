package httpclient

import (
	"context"

	// Packages
	client "github.com/mutablelogic/go-client"
	schema "github.com/mutablelogic/go-mediaserver/profile/schema"
)

///////////////////////////////////////////////////////////////////////////////
// PUBLIC METHODS

// ListCodecs returns the encoders and decoders which match the request,
// from its offset and up to its limit, and the count of all those which match. They
// have their options when the request has a name.
func (c *Client) ListCodecs(ctx context.Context, req schema.CodecListRequest) (*schema.CodecList, error) {
	var response schema.CodecList
	if err := c.DoWithContext(ctx, client.MethodGet, &response, client.OptPath("codec"), client.OptQuery(req.Query())); err != nil {
		return nil, err
	}
	return &response, nil
}
