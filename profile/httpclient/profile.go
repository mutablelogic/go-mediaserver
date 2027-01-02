package httpclient

import (
	"context"
	"net/http"

	// Packages
	client "github.com/mutablelogic/go-client"
	schema "github.com/mutablelogic/go-mediaserver/profile/schema"
	httpresponse "github.com/mutablelogic/go-server/pkg/httpresponse"
	types "github.com/mutablelogic/go-server/pkg/types"
)

///////////////////////////////////////////////////////////////////////////////
// PUBLIC METHODS

// ListProfiles returns the saved profiles, from the request's offset and up to its
// limit, and the count of all of them.
func (c *Client) ListProfiles(ctx context.Context, req schema.ProfileListRequest) (*schema.ProfileList, error) {
	var response schema.ProfileList
	if err := c.DoWithContext(ctx, client.MethodGet, &response, client.OptPath("profile"), client.OptQuery(req.Query())); err != nil {
		return nil, err
	}
	return &response, nil
}

// GetProfile returns a saved profile by its name, or a 404 error when there's none.
func (c *Client) GetProfile(ctx context.Context, name string) (*schema.Profile, error) {
	return c.profileDo(ctx, client.MethodGet, name)
}

// CreateProfile saves a new profile. It's a 400 error when the server can't use the
// settings, and a 409 error when there's one with the name.
func (c *Client) CreateProfile(ctx context.Context, name string, meta schema.ProfileMeta) (*schema.Profile, error) {
	payload, err := client.NewJSONRequest(schema.ProfileCreateRequest{Name: name, ProfileMeta: meta})
	if err != nil {
		return nil, err
	}
	var response schema.Profile
	if err := c.DoWithContext(ctx, payload, &response, client.OptPath("profile")); err != nil {
		return nil, err
	}
	return &response, nil
}

// UpdateProfile replaces the description and settings of a saved profile. The serial is
// that of the profile which was read, and it's a 409 error when it was updated since.
func (c *Client) UpdateProfile(ctx context.Context, name string, serial uint64, meta schema.ProfileMeta) (*schema.Profile, error) {
	payload, err := client.NewJSONRequestEx(http.MethodPut, meta, types.ContentTypeAny)
	if err != nil {
		return nil, err
	}
	return c.profileDo(ctx, payload, name, client.OptQuery(schema.ProfileSerialRequest{Serial: serial}.Query()))
}

// DeleteProfile deletes a saved profile, and returns it as it was. The serial is that of
// the profile which was read, and it's a 409 error when it was updated since.
func (c *Client) DeleteProfile(ctx context.Context, name string, serial uint64) (*schema.Profile, error) {
	return c.profileDo(ctx, client.MethodDelete, name, client.OptQuery(schema.ProfileSerialRequest{Serial: serial}.Query()))
}

///////////////////////////////////////////////////////////////////////////////
// PRIVATE METHODS

// profileDo makes a request of a saved profile, and returns it
func (c *Client) profileDo(ctx context.Context, payload client.Payload, name string, opts ...client.RequestOpt) (*schema.Profile, error) {
	// Without a name, the path is the list's
	if name == "" {
		return nil, httpresponse.ErrBadRequest.With("no profile name")
	}
	var response schema.Profile
	if err := c.DoWithContext(ctx, payload, &response, append(opts, client.OptPath("profile", name))...); err != nil {
		return nil, err
	}
	return &response, nil
}
