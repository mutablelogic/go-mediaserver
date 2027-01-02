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

func Test_ChannelLayout_001(t *testing.T) {
	// A page is of those which match, as is the count
	manager := test.NewProfileManager(t)
	all, err := manager.ListChannelLayouts(t.Context(), schema.ChannelLayoutListRequest{})
	require.NoError(t, err)
	assert.Len(t, all.Body, int(all.Count))

	req := schema.ChannelLayoutListRequest{NumChannels: types.Ptr(uint64(6))}
	req.Limit = types.Ptr(uint64(2))
	list, err := manager.ListChannelLayouts(t.Context(), req)
	require.NoError(t, err)
	assert.Len(t, list.Body, 2)
	assert.Greater(t, list.Count, uint64(2))
	assert.Less(t, list.Count, all.Count)
	for _, layout := range list.Body {
		assert.Equal(t, 6, layout.NumChannels, layout.Name)
	}

	list, err = manager.ListChannelLayouts(t.Context(), schema.ChannelLayoutListRequest{Name: types.Ptr("stereo")})
	require.NoError(t, err)
	if assert.Len(t, list.Body, 1) {
		assert.Equal(t, gomedia.ChannelLayout{Name: "stereo", NumChannels: 2}, list.Body[0])
	}
}

func Test_ChannelLayout_002(t *testing.T) {
	// Each of the list is got by its name
	manager := test.NewProfileManager(t)
	list, err := manager.ListChannelLayouts(t.Context(), schema.ChannelLayoutListRequest{})
	require.NoError(t, err)
	for _, want := range list.Body {
		layout, err := manager.GetChannelLayout(t.Context(), want.Name)
		if assert.NoError(t, err) {
			assert.Equal(t, want, *layout)
		}
	}
	for _, name := range []string{"", "abacus", "Stereo"} {
		layout, err := manager.GetChannelLayout(t.Context(), name)
		assert.ErrorIs(t, err, gomedia.ErrNotFound, name)
		assert.Nil(t, layout)
	}
}
