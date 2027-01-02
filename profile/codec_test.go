package profile_test

import (
	"slices"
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
	// A name is of both an encoder and a decoder, with their options
	manager := test.NewProfileManager(t)
	list, err := manager.ListCodecs(t.Context(), schema.CodecListRequest{Name: types.Ptr("aac")})
	require.NoError(t, err)
	assert.EqualValues(t, 2, list.Count)
	require.Len(t, list.Body, 2)
	assert.NotEqual(t, list.Body[0].IsEncoder, list.Body[1].IsEncoder)
	for _, codec := range list.Body {
		assert.Equal(t, "aac", codec.Name)
		assert.NotEmpty(t, codec.Opts)
	}

	// There's no error when there's none
	list, err = manager.ListCodecs(t.Context(), schema.CodecListRequest{Name: types.Ptr("abacus")})
	require.NoError(t, err)
	assert.Zero(t, list.Count)
	assert.NotNil(t, list.Body)
	assert.Empty(t, list.Body)
}

func Test_Codec_002(t *testing.T) {
	// Each filter has only those which match, and no options
	manager := test.NewProfileManager(t)
	all, err := manager.ListCodecs(t.Context(), schema.CodecListRequest{})
	require.NoError(t, err)
	assert.Len(t, all.Body, int(all.Count))

	for name, test := range map[string]struct {
		req   schema.CodecListRequest
		match func(gomedia.Codec) bool
	}{
		"type":        {schema.CodecListRequest{Type: types.Ptr(gomedia.Subtitle)}, func(c gomedia.Codec) bool { return c.Type == gomedia.Subtitle }},
		"encoder":     {schema.CodecListRequest{IsEncoder: types.Ptr(true)}, func(c gomedia.Codec) bool { return c.IsEncoder }},
		"not encoder": {schema.CodecListRequest{IsEncoder: types.Ptr(false)}, func(c gomedia.Codec) bool { return !c.IsEncoder }},
		"decoder":     {schema.CodecListRequest{IsDecoder: types.Ptr(true)}, func(c gomedia.Codec) bool { return c.IsDecoder }},
		"hardware":    {schema.CodecListRequest{Hardware: types.Ptr("abacus")}, func(c gomedia.Codec) bool { return slices.Contains(c.Hardware, "abacus") }},
		"both": {schema.CodecListRequest{Type: types.Ptr(gomedia.Audio), IsEncoder: types.Ptr(true)}, func(c gomedia.Codec) bool {
			return c.Type == gomedia.Audio && c.IsEncoder
		}},
	} {
		t.Run(name, func(t *testing.T) {
			want := slices.DeleteFunc(slices.Clone(all.Body), func(c gomedia.Codec) bool { return !test.match(c) })
			list, err := manager.ListCodecs(t.Context(), test.req)
			require.NoError(t, err)
			assert.EqualValues(t, len(want), list.Count)
			assert.Equal(t, want, list.Body)
			for _, codec := range list.Body {
				assert.Empty(t, codec.Opts, codec.Name)
			}
		})
	}
}

func Test_Codec_003(t *testing.T) {
	// A codec is listed by each type of device which it can use, if any can
	manager := test.NewProfileManager(t)
	all, err := manager.ListCodecs(t.Context(), schema.CodecListRequest{})
	require.NoError(t, err)
	index := slices.IndexFunc(all.Body, func(c gomedia.Codec) bool { return len(c.Hardware) > 0 })
	if index < 0 {
		t.Skip("no codec uses hardware")
	}
	hardware := all.Body[index].Hardware[0]
	list, err := manager.ListCodecs(t.Context(), schema.CodecListRequest{Hardware: &hardware})
	require.NoError(t, err)
	assert.Contains(t, list.Body, all.Body[index])
	assert.Less(t, list.Count, all.Count)
	for _, codec := range list.Body {
		assert.Contains(t, codec.Hardware, hardware, codec.Name)
	}
}
