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

func Test_List_001(t *testing.T) {
	// Every list is sorted by name
	manager := test.NewProfileManager(t)
	names := make(map[string][]string)

	pixels, err := manager.ListPixelFormats(t.Context(), schema.PixelFormatListRequest{})
	require.NoError(t, err)
	for _, v := range pixels.Body {
		names["pixel formats"] = append(names["pixel formats"], v.Name)
	}
	samples, err := manager.ListSampleFormats(t.Context(), schema.SampleFormatListRequest{})
	require.NoError(t, err)
	for _, v := range samples.Body {
		names["sample formats"] = append(names["sample formats"], v.Name)
	}
	layouts, err := manager.ListChannelLayouts(t.Context(), schema.ChannelLayoutListRequest{})
	require.NoError(t, err)
	for _, v := range layouts.Body {
		names["channel layouts"] = append(names["channel layouts"], v.Name)
	}
	codecs, err := manager.ListCodecs(t.Context(), schema.CodecListRequest{})
	require.NoError(t, err)
	for _, v := range codecs.Body {
		names["codecs"] = append(names["codecs"], v.Name)
	}
	formats, err := manager.ListFormats(t.Context(), schema.FormatListRequest{})
	require.NoError(t, err)
	for _, v := range formats.Body {
		names["formats"] = append(names["formats"], v.Name)
	}

	assert.Len(t, names, 5)
	for name, list := range names {
		assert.True(t, slices.IsSorted(list), name)
	}
}

func Test_List_002(t *testing.T) {
	// The pages are of the sorted list, one after another
	manager := test.NewProfileManager(t)
	all, err := manager.ListCodecs(t.Context(), schema.CodecListRequest{})
	require.NoError(t, err)
	var pages []gomedia.Codec
	for offset := uint64(0); offset < all.Count; offset += 100 {
		page, err := manager.ListCodecs(t.Context(), schema.CodecListRequest{OffsetLimit: types.OffsetLimit{Offset: offset, Limit: types.Ptr(uint64(100))}})
		require.NoError(t, err)
		pages = append(pages, page.Body...)
	}
	assert.Equal(t, all.Body, pages)
}
