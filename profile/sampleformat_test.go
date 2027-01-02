package profile_test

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

func Test_SampleFormat_001(t *testing.T) {
	// A page is of those which match, as is the count
	manager := test.NewProfileManager(t)
	all, err := manager.ListSampleFormats(t.Context(), schema.SampleFormatListRequest{})
	require.NoError(t, err)
	assert.Len(t, all.Body, int(all.Count))

	var count uint64
	for _, planar := range []bool{true, false} {
		req := schema.SampleFormatListRequest{IsPlanar: types.Ptr(planar)}
		req.Limit = types.Ptr(uint64(2))
		list, err := manager.ListSampleFormats(t.Context(), req)
		require.NoError(t, err)
		assert.Len(t, list.Body, 2)
		for _, format := range list.Body {
			assert.Equal(t, planar, format.IsPlanar, format.Name)
		}
		count += list.Count
	}
	assert.Equal(t, all.Count, count)

	list, err := manager.ListSampleFormats(t.Context(), schema.SampleFormatListRequest{Name: types.Ptr("s16")})
	require.NoError(t, err)
	if assert.Len(t, list.Body, 1) {
		assert.Equal(t, gomedia.SampleFormat{Name: "s16", ByteDepth: 2}, list.Body[0])
	}
}

func Test_SampleFormat_002(t *testing.T) {
	// Each of the list is got by its name
	manager := test.NewProfileManager(t)
	list, err := manager.ListSampleFormats(t.Context(), schema.SampleFormatListRequest{})
	require.NoError(t, err)
	for _, want := range list.Body {
		format, err := manager.GetSampleFormat(t.Context(), want.Name)
		if assert.NoError(t, err) {
			assert.Equal(t, want, *format)
		}
	}
	for _, name := range []string{"", "abacus", "FLTP"} {
		format, err := manager.GetSampleFormat(t.Context(), name)
		assert.ErrorIs(t, err, gomedia.ErrNotFound, name)
		assert.Nil(t, format)
	}
}
