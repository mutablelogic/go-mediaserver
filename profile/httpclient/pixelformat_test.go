package httpclient_test

import (
	"errors"
	"net/http"
	"testing"

	// Packages
	schema "github.com/mutablelogic/go-mediaserver/profile/schema"
	test "github.com/mutablelogic/go-mediaserver/test"
	httpresponse "github.com/mutablelogic/go-server/pkg/httpresponse"
	types "github.com/mutablelogic/go-server/pkg/types"
	assert "github.com/stretchr/testify/assert"
	require "github.com/stretchr/testify/require"
)

///////////////////////////////////////////////////////////////////////////////
// TESTS

func Test_PixelFormat_001(t *testing.T) {
	// Pixel formats are listed a page at a time, with the count of those which match
	client := test.NewProfileClient(t)
	all, err := client.ListPixelFormats(t.Context(), schema.PixelFormatListRequest{})
	require.NoError(t, err)
	assert.Len(t, all.Body, int(all.Count))
	require.Greater(t, len(all.Body), 5)

	var req schema.PixelFormatListRequest
	req.Offset, req.Limit = 2, types.Ptr(uint64(3))
	page, err := client.ListPixelFormats(t.Context(), req)
	require.NoError(t, err)
	assert.Equal(t, all.Count, page.Count)
	assert.Equal(t, all.Body[2:5], page.Body)
}

func Test_PixelFormat_002(t *testing.T) {
	// The filters reach the server
	client := test.NewProfileClient(t)
	var planes schema.PixelFormatListRequest
	planes.NumPlanes = types.Ptr(uint64(3))
	list, err := client.ListPixelFormats(t.Context(), planes)
	require.NoError(t, err)
	assert.NotEmpty(t, list.Body)
	for _, format := range list.Body {
		assert.Equal(t, 3, format.NumPlanes, format.Name)
	}

	var name schema.PixelFormatListRequest
	name.Name = types.Ptr("yuv420p")
	list, err = client.ListPixelFormats(t.Context(), name)
	require.NoError(t, err)
	if assert.Len(t, list.Body, 1) {
		assert.Equal(t, "yuv420p", list.Body[0].Name)
	}
}

func Test_PixelFormat_003(t *testing.T) {
	// A pixel format is got by its name
	client := test.NewProfileClient(t)
	format, err := client.GetPixelFormat(t.Context(), "yuv420p")
	require.NoError(t, err)
	assert.Equal(t, "yuv420p", format.Name)
	assert.Equal(t, 3, format.NumPlanes)

	_, err = client.GetPixelFormat(t.Context(), "")
	assert.ErrorIs(t, err, httpresponse.ErrBadRequest)

	// A name is one part of the path, whatever is in it
	for _, name := range []string{"abacus", "yuv420p/abacus", "../pixelformat"} {
		_, err = client.GetPixelFormat(t.Context(), name)
		response, ok := errors.AsType[httpresponse.ErrResponse](err)
		if assert.True(t, ok, "%q: %v", name, err) {
			assert.Equal(t, http.StatusNotFound, response.Code, name)
			assert.Contains(t, response.Reason, name)
		}
	}
}
