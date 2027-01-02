package httpclient_test

import (
	"testing"

	// Packages
	gomedia "github.com/mutablelogic/go-media"
	schema "github.com/mutablelogic/go-mediaserver/profile/schema"
	test "github.com/mutablelogic/go-mediaserver/test"
	types "github.com/mutablelogic/go-server/pkg/types"
	assert "github.com/stretchr/testify/assert"
	require "github.com/stretchr/testify/require"
)

func Test_Codec_001(t *testing.T) {
	// The page and the filters reach the server
	client := test.NewProfileClient(t)
	req := schema.CodecListRequest{Type: types.Ptr(gomedia.Audio), IsEncoder: types.Ptr(true), IsDecoder: types.Ptr(false)}
	req.Offset, req.Limit = 1, types.Ptr(uint64(2))
	list, err := client.ListCodecs(t.Context(), req)
	require.NoError(t, err)
	assert.Greater(t, list.Count, uint64(2))
	assert.Len(t, list.Body, 2)
	assert.Equal(t, req, list.CodecListRequest)
	for _, codec := range list.Body {
		assert.Equal(t, gomedia.Audio, codec.Type, codec.Name)
		assert.True(t, codec.IsEncoder, codec.Name)
	}

	list, err = client.ListCodecs(t.Context(), schema.CodecListRequest{Hardware: types.Ptr("abacus")})
	require.NoError(t, err)
	assert.Empty(t, list.Body)
}

func Test_Codec_002(t *testing.T) {
	// A name has the encoder and the decoder, with their options
	client := test.NewProfileClient(t)
	list, err := client.ListCodecs(t.Context(), schema.CodecListRequest{Name: types.Ptr("aac")})
	require.NoError(t, err)
	assert.Len(t, list.Body, 2)
	for _, codec := range list.Body {
		assert.Equal(t, "aac", codec.Name)
		assert.NotEmpty(t, codec.Opts)
	}
}
