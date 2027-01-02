package httpclient_test

import (
	"testing"

	// Packages
	schema "github.com/mutablelogic/go-mediaserver/profile/schema"
	test "github.com/mutablelogic/go-mediaserver/test"
	types "github.com/mutablelogic/go-server/pkg/types"
	assert "github.com/stretchr/testify/assert"
	require "github.com/stretchr/testify/require"
)

func Test_Format_001(t *testing.T) {
	// The page and the filters reach the server
	client := test.NewProfileClient(t)
	req := schema.FormatListRequest{IsInput: types.Ptr(false), IsOutput: types.Ptr(true)}
	req.Offset, req.Limit = 1, types.Ptr(uint64(2))
	list, err := client.ListFormats(t.Context(), req)
	require.NoError(t, err)
	assert.Greater(t, list.Count, uint64(2))
	assert.Len(t, list.Body, 2)
	assert.Equal(t, req, list.FormatListRequest)
	for _, format := range list.Body {
		assert.True(t, format.IsOutput, format.Name)
	}

	list, err = client.ListFormats(t.Context(), schema.FormatListRequest{Ext: types.Ptr("mkv")})
	require.NoError(t, err)
	assert.NotEmpty(t, list.Body)
	for _, format := range list.Body {
		assert.Contains(t, format.Ext, "mkv", format.Name)
	}
}

func Test_Format_002(t *testing.T) {
	// A name has what can be read and written, with the codecs and options
	client := test.NewProfileClient(t)
	list, err := client.ListFormats(t.Context(), schema.FormatListRequest{Name: types.Ptr("mp4")})
	require.NoError(t, err)
	if assert.Len(t, list.Body, 2) {
		assert.NotEmpty(t, list.Body[0].Opts)
		assert.NotEmpty(t, list.Body[1].Opts)
		assert.Contains(t, list.Body[1].Audio, "aac")
	}
}
