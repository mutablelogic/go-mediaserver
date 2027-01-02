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

func Test_SampleFormat_001(t *testing.T) {
	// The page and the filters reach the server, whether true or false
	client := test.NewProfileClient(t)
	for _, planar := range []bool{true, false} {
		req := schema.SampleFormatListRequest{IsPlanar: types.Ptr(planar)}
		req.Offset, req.Limit = 1, types.Ptr(uint64(2))
		list, err := client.ListSampleFormats(t.Context(), req)
		require.NoError(t, err)
		assert.Greater(t, list.Count, uint64(2))
		assert.Len(t, list.Body, 2)
		for _, format := range list.Body {
			assert.Equal(t, planar, format.IsPlanar, format.Name)
		}
	}

	list, err := client.ListSampleFormats(t.Context(), schema.SampleFormatListRequest{Name: types.Ptr("fltp")})
	require.NoError(t, err)
	if assert.Len(t, list.Body, 1) {
		assert.Equal(t, "fltp", list.Body[0].Name)
	}
}

func Test_SampleFormat_002(t *testing.T) {
	// A sample format is got by its name
	client := test.NewProfileClient(t)
	format, err := client.GetSampleFormat(t.Context(), "fltp")
	require.NoError(t, err)
	assert.Equal(t, "fltp", format.Name)
	assert.Equal(t, 4, format.ByteDepth)
	assert.True(t, format.IsPlanar)

	_, err = client.GetSampleFormat(t.Context(), "")
	assert.ErrorIs(t, err, httpresponse.ErrBadRequest)

	_, err = client.GetSampleFormat(t.Context(), "abacus")
	response, ok := errors.AsType[httpresponse.ErrResponse](err)
	if assert.True(t, ok, "%v", err) {
		assert.Equal(t, http.StatusNotFound, response.Code)
	}
}
