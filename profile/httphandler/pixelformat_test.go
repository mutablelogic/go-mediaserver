package httphandler_test

import (
	"encoding/json"
	"errors"
	"net/http"
	"net/url"
	"testing"

	// Packages
	client "github.com/mutablelogic/go-client"
	schema "github.com/mutablelogic/go-mediaserver/profile/schema"
	test "github.com/mutablelogic/go-mediaserver/test"
	httpresponse "github.com/mutablelogic/go-server/pkg/httpresponse"
	types "github.com/mutablelogic/go-server/pkg/types"
	assert "github.com/stretchr/testify/assert"
	require "github.com/stretchr/testify/require"
)

func Test_PixelFormat_001(t *testing.T) {
	// Pixel formats are listed a page at a time, with the count of those which match
	c := test.NewProfileClient(t)
	all, err := c.ListPixelFormats(t.Context(), schema.PixelFormatListRequest{})
	require.NoError(t, err)
	assert.Len(t, all.Body, int(all.Count))

	var req schema.PixelFormatListRequest
	req.NumPlanes, req.Offset, req.Limit = types.Ptr(uint64(3)), 1, types.Ptr(uint64(1))
	page, err := c.ListPixelFormats(t.Context(), req)
	require.NoError(t, err)
	assert.Less(t, page.Count, all.Count)
	assert.EqualValues(t, 1, page.Offset)
	if assert.Len(t, page.Body, 1) {
		assert.Equal(t, 3, page.Body[0].NumPlanes)
	}
}

func Test_PixelFormat_002(t *testing.T) {
	// A page with none has an empty list, rather than null
	c := test.NewProfileClient(t)
	var empty map[string]json.RawMessage
	require.NoError(t, c.DoWithContext(t.Context(), client.MethodGet, &empty,
		client.OptPath("pixelformat"), client.OptQuery(url.Values{"name": {"abacus"}})))
	assert.JSONEq(t, `[]`, string(empty["body"]))
	assert.JSONEq(t, `0`, string(empty["count"]))
}

func Test_PixelFormat_003(t *testing.T) {
	// A query which isn't valid is a bad request
	c := test.NewProfileClient(t)
	for _, query := range []url.Values{
		{"limit": {"-1"}}, {"offset": {"first"}}, {"num_planes": {"three"}},
	} {
		err := c.DoWithContext(t.Context(), client.MethodGet, nil, client.OptPath("pixelformat"), client.OptQuery(query))
		response, ok := errors.AsType[httpresponse.ErrResponse](err)
		if assert.True(t, ok, "%v: %v", query, err) {
			assert.Equal(t, http.StatusBadRequest, response.Code, query)
			assert.NotEmpty(t, response.Reason, query)
		}
	}
}

func Test_PixelFormat_004(t *testing.T) {
	// A pixel format is got by its name
	c := test.NewProfileClient(t)
	format, err := c.GetPixelFormat(t.Context(), "yuv420p")
	require.NoError(t, err)
	assert.Equal(t, "yuv420p", format.Name)

	_, err = c.GetPixelFormat(t.Context(), "abacus")
	response, ok := errors.AsType[httpresponse.ErrResponse](err)
	if assert.True(t, ok, "%v", err) {
		assert.Equal(t, http.StatusNotFound, response.Code)
	}
}
