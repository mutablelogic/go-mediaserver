package profile_test

import (
	"context"
	"math"
	"testing"

	// Packages
	gomedia "github.com/mutablelogic/go-media"
	schema "github.com/mutablelogic/go-mediaserver/profile/schema"
	test "github.com/mutablelogic/go-mediaserver/test"
	types "github.com/mutablelogic/go-server/pkg/types"
	assert "github.com/stretchr/testify/assert"
)

func Test_PixelFormat_001(t *testing.T) {
	assert := assert.New(t)
	profile := test.NewProfileManager(t)
	assert.NotNil(profile)

	response, err := profile.ListPixelFormats(context.Background(), schema.PixelFormatListRequest{})
	assert.NoError(err)
	assert.NotNil(response)
	t.Log(response)

}

func Test_PixelFormat_002(t *testing.T) {
	manager := test.NewProfileManager(t)
	list := func(req schema.PixelFormatListRequest) schema.PixelFormatList {
		t.Helper()
		response, err := manager.ListPixelFormats(context.Background(), req)
		assert.NoError(t, err)
		return response
	}

	// Without an offset or limit, it's every format
	all := list(schema.PixelFormatListRequest{})
	total := all.Count
	assert.Greater(t, total, uint64(10))
	assert.Len(t, all.Body, int(total))
	assert.Nil(t, all.Limit)

	for _, test := range []struct {
		name       string
		offset     uint64
		limit      *uint64
		start, end uint64
	}{
		{"limit", 0, types.Ptr(uint64(5)), 0, 5},
		{"offset", 5, nil, 5, total},
		{"both", 5, types.Ptr(uint64(3)), 5, 8},
		{"last page", total - 2, types.Ptr(uint64(10)), total - 2, total},
		{"limit past the end", 0, types.Ptr(uint64(math.MaxUint64)), 0, total},
		{"zero limit", 0, types.Ptr(uint64(0)), 0, 0},
		{"offset at the end", total, types.Ptr(uint64(10)), total, total},
		{"offset past the end", math.MaxUint64, types.Ptr(uint64(10)), total, total},
		{"offset past the end, no limit", total + 1, nil, total, total},
	} {
		t.Run(test.name, func(t *testing.T) {
			var limit uint64
			if test.limit != nil {
				limit = *test.limit
			}
			page := list(schema.PixelFormatListRequest{OffsetLimit: types.OffsetLimit{Offset: test.offset, Limit: test.limit}})
			assert.Equal(t, total, page.Count)
			assert.Equal(t, test.offset, page.Offset)
			assert.NotNil(t, page.Body) // It's [] in JSON, rather than null
			assert.Equal(t, all.Body[test.start:test.end], page.Body)
			if test.limit != nil {
				assert.Equal(t, test.end-test.start, *page.Limit)
				assert.Equal(t, limit, *test.limit, "the request is changed")
			}
		})
	}
}

// The count is of the formats which match the filter
func Test_PixelFormat_003(t *testing.T) {
	manager := test.NewProfileManager(t)
	req := schema.PixelFormatListRequest{OffsetLimit: types.OffsetLimit{Limit: types.Ptr(uint64(2))}}
	req.NumPlanes = types.Ptr(uint64(3))
	response, err := manager.ListPixelFormats(context.Background(), req)
	assert.NoError(t, err)
	assert.Len(t, response.Body, 2)
	assert.Greater(t, response.Count, uint64(2))
	for _, format := range response.Body {
		assert.Equal(t, 3, format.NumPlanes)
	}

	req = schema.PixelFormatListRequest{}
	req.Name = types.Ptr("yuv420p")
	response, err = manager.ListPixelFormats(context.Background(), req)
	assert.NoError(t, err)
	assert.Equal(t, uint64(1), response.Count)
	assert.Len(t, response.Body, 1)
}

func Test_PixelFormat_004(t *testing.T) {
	manager := test.NewProfileManager(t)

	// Each of the list
	list, err := manager.ListPixelFormats(context.Background(), schema.PixelFormatListRequest{})
	assert.NoError(t, err)
	for _, want := range list.Body {
		format, err := manager.GetPixelFormat(context.Background(), want.Name)
		if assert.NoError(t, err) {
			assert.Equal(t, want, *format)
		}
	}

	for _, name := range []string{"", "abacus", "YUV420P"} {
		format, err := manager.GetPixelFormat(context.Background(), name)
		assert.ErrorIs(t, err, gomedia.ErrNotFound, name)
		assert.Nil(t, format)
	}
}
