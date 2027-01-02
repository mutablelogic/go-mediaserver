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

func Test_ChannelLayout_001(t *testing.T) {
	// The page and the filters reach the server
	client := test.NewProfileClient(t)
	req := schema.ChannelLayoutListRequest{NumChannels: types.Ptr(uint64(6))}
	req.Offset, req.Limit = 1, types.Ptr(uint64(2))
	list, err := client.ListChannelLayouts(t.Context(), req)
	require.NoError(t, err)
	assert.Greater(t, list.Count, uint64(2))
	assert.Len(t, list.Body, 2)
	for _, layout := range list.Body {
		assert.Equal(t, 6, layout.NumChannels, layout.Name)
	}

	list, err = client.ListChannelLayouts(t.Context(), schema.ChannelLayoutListRequest{Name: types.Ptr("stereo")})
	require.NoError(t, err)
	if assert.Len(t, list.Body, 1) {
		assert.Equal(t, "stereo", list.Body[0].Name)
	}
}

func Test_ChannelLayout_002(t *testing.T) {
	// Each channel layout is got by its name, such as "5.1(side)"
	client := test.NewProfileClient(t)
	list, err := client.ListChannelLayouts(t.Context(), schema.ChannelLayoutListRequest{})
	require.NoError(t, err)
	require.NotEmpty(t, list.Body)
	for _, want := range list.Body {
		layout, err := client.GetChannelLayout(t.Context(), want.Name)
		if assert.NoError(t, err, want.Name) {
			assert.Equal(t, want, *layout)
		}
	}

	_, err = client.GetChannelLayout(t.Context(), "")
	assert.ErrorIs(t, err, httpresponse.ErrBadRequest)

	_, err = client.GetChannelLayout(t.Context(), "abacus")
	response, ok := errors.AsType[httpresponse.ErrResponse](err)
	if assert.True(t, ok, "%v", err) {
		assert.Equal(t, http.StatusNotFound, response.Code)
	}
}
