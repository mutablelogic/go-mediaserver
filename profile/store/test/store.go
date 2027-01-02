// Package test has the tests which every store of profiles passes
package test

import (
	"context"
	"encoding/json"
	"fmt"
	"math"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	// Packages
	gomedia "github.com/mutablelogic/go-media"
	mediaserver "github.com/mutablelogic/go-mediaserver"
	schema "github.com/mutablelogic/go-mediaserver/profile/schema"
	store "github.com/mutablelogic/go-mediaserver/profile/store"
	httpresponse "github.com/mutablelogic/go-server/pkg/httpresponse"
	types "github.com/mutablelogic/go-server/pkg/types"
	assert "github.com/stretchr/testify/assert"
	require "github.com/stretchr/testify/require"
)

// Store runs the tests, each with a new store, which is empty
func Store(t *testing.T, open func(*testing.T) store.Store) {
	for name, fn := range map[string]func(*testing.T, store.Store){
		"Create": create, "Update": update, "Delete": remove, "List": list, "Concurrent": concurrent, "Cancelled": cancelled,
	} {
		t.Run(name, func(t *testing.T) { fn(t, open(t)) })
	}
}

// Meta returns the description and settings of a profile, with a value of each kind
func Meta(t *testing.T, description string) schema.ProfileMeta {
	t.Helper()
	var meta schema.ProfileMeta
	require.NoError(t, json.Unmarshal([]byte(`{
		"output":{"format":"mp4","options":{"movflags":"faststart"}},
		"video":{"codec":"h264","hardware":"auto","width":1280,"frame_rate":23.976,"color_space":"bt709","options":{"libx264":{"crf":22}}},
		"audio":{"codec":"aac","audio_bitrate":9007199254740993,"channel_layout":"stereo"}}`), &meta))
	meta.Description = description
	return meta
}

func create(t *testing.T, s store.Store) {
	// It's what was given, and the same when it's read
	before, meta := time.Now(), Meta(t, "É 日本 'quoted'")
	created, err := s.Create(t.Context(), "web-720p", meta)
	require.NoError(t, err)
	assert.Equal(t, "web-720p", created.Name)
	assert.Equal(t, uint64(1), created.Serial)
	assert.Equal(t, meta, created.ProfileMeta)
	assert.WithinRange(t, created.CreatedAt, before.Add(-time.Second), time.Now().Add(time.Second))
	assert.Nil(t, created.ModifiedAt)
	got, err := s.Get(t.Context(), "web-720p")
	require.NoError(t, err)
	assert.Equal(t, created, got)

	// Names are unique, and a name's case matters
	_, err = s.Create(t.Context(), "web-720p", schema.ProfileMeta{})
	assert.ErrorIs(t, mediaserver.HTTPErr(err), httpresponse.ErrConflict)
	_, err = s.Create(t.Context(), "WEB-720p", schema.ProfileMeta{})
	assert.NoError(t, err)
	got, err = s.Get(t.Context(), "web-720p")
	require.NoError(t, err)
	assert.Equal(t, created, got)

	// A profile needs a name
	_, err = s.Create(t.Context(), " ", meta)
	assert.ErrorIs(t, mediaserver.HTTPErr(err), httpresponse.ErrBadRequest)
	_, err = s.Get(t.Context(), "other")
	assert.ErrorIs(t, mediaserver.HTTPErr(err), httpresponse.ErrNotFound)
}

func update(t *testing.T, s store.Store) {
	created, err := s.Create(t.Context(), "a", Meta(t, "one"))
	require.NoError(t, err)

	// What isn't set is removed
	meta := schema.ProfileMeta{Description: "two", Output: gomedia.Output{Format: "mp3"}}
	updated, err := s.Update(t.Context(), "a", created.Serial, meta)
	require.NoError(t, err)
	assert.Equal(t, uint64(2), updated.Serial)
	assert.Equal(t, meta, updated.ProfileMeta)
	assert.Equal(t, created.CreatedAt, updated.CreatedAt)
	if assert.NotNil(t, updated.ModifiedAt) {
		assert.False(t, updated.ModifiedAt.Before(created.CreatedAt))
	}

	// An update of what was read before is a conflict, and changes nothing
	for _, serial := range []uint64{0, created.Serial, 3, math.MaxUint64} {
		_, err = s.Update(t.Context(), "a", serial, Meta(t, "three"))
		assert.ErrorIs(t, mediaserver.HTTPErr(err), httpresponse.ErrConflict, "serial %d", serial)
	}
	got, err := s.Get(t.Context(), "a")
	require.NoError(t, err)
	assert.Equal(t, updated, got)

	_, err = s.Update(t.Context(), "b", 1, meta)
	assert.ErrorIs(t, mediaserver.HTTPErr(err), httpresponse.ErrNotFound)
}

func remove(t *testing.T, s store.Store) {
	created, err := s.Create(t.Context(), "a", Meta(t, "one"))
	require.NoError(t, err)
	updated, err := s.Update(t.Context(), "a", created.Serial, Meta(t, "two"))
	require.NoError(t, err)

	// It's deleted when the serial is the stored one
	_, err = s.Delete(t.Context(), "a", created.Serial)
	assert.ErrorIs(t, mediaserver.HTTPErr(err), httpresponse.ErrConflict)
	deleted, err := s.Delete(t.Context(), "a", updated.Serial)
	require.NoError(t, err)
	assert.Equal(t, updated, deleted)
	_, err = s.Get(t.Context(), "a")
	assert.ErrorIs(t, mediaserver.HTTPErr(err), httpresponse.ErrNotFound)
	_, err = s.Delete(t.Context(), "a", updated.Serial)
	assert.ErrorIs(t, mediaserver.HTTPErr(err), httpresponse.ErrNotFound)

	// The name can be used again
	again, err := s.Create(t.Context(), "a", Meta(t, "three"))
	require.NoError(t, err)
	assert.Equal(t, uint64(1), again.Serial)
}

func list(t *testing.T, s store.Store) {
	// An empty list isn't nil, so it's [] in JSON
	empty, err := s.List(t.Context(), schema.ProfileListRequest{})
	require.NoError(t, err)
	assert.Zero(t, empty.Count)
	assert.NotNil(t, empty.Body)

	for _, name := range []string{"c", "a", "e", "b", "d"} {
		_, err := s.Create(t.Context(), name, Meta(t, name))
		require.NoError(t, err)
	}
	for _, test := range []struct {
		offset uint64
		limit  *uint64
		want   string
	}{
		{0, nil, "[a b c d e]"}, {0, types.Ptr(uint64(2)), "[a b]"}, {2, types.Ptr(uint64(2)), "[c d]"}, {4, types.Ptr(uint64(2)), "[e]"},
		{3, nil, "[d e]"}, {0, types.Ptr(uint64(0)), "[]"}, {9, nil, "[]"},
		{math.MaxUint64, nil, "[]"}, {0, types.Ptr(uint64(math.MaxUint64)), "[a b c d e]"},
	} {
		req := schema.ProfileListRequest{OffsetLimit: types.OffsetLimit{Offset: test.offset, Limit: test.limit}}
		page, err := s.List(t.Context(), req)
		require.NoError(t, err, "%v", req)
		names := []string{}
		for _, p := range page.Body {
			names = append(names, p.Name)
			assert.Equal(t, p.Name, p.Description)
		}
		assert.Equal(t, test.want, fmt.Sprint(names))
		assert.Equal(t, uint64(5), page.Count)
		assert.Equal(t, test.offset, page.Offset)
		if assert.NotNil(t, page.Limit) {
			assert.Equal(t, uint64(len(names)), *page.Limit)
		}
	}
}

func concurrent(t *testing.T, s store.Store) {
	_, err := s.Create(t.Context(), "a", Meta(t, "one"))
	require.NoError(t, err)

	// One of those which update what was read at once isn't a conflict
	var wg sync.WaitGroup
	var updated atomic.Int32
	for i := range 20 {
		wg.Go(func() {
			if _, err := s.Update(t.Context(), "a", 1, schema.ProfileMeta{Description: fmt.Sprint(i)}); err == nil {
				updated.Add(1)
			} else {
				assert.ErrorIs(t, mediaserver.HTTPErr(err), httpresponse.ErrConflict)
			}
		})
	}
	wg.Wait()
	assert.Equal(t, int32(1), updated.Load())
	got, err := s.Get(t.Context(), "a")
	require.NoError(t, err)
	assert.Equal(t, uint64(2), got.Serial)
}

func cancelled(t *testing.T, s store.Store) {
	ctx, cancel := context.WithCancel(t.Context())
	cancel()
	_, err := s.Create(ctx, "a", Meta(t, "one"))
	assert.ErrorIs(t, err, context.Canceled)
	_, err = s.Get(t.Context(), "a")
	assert.ErrorIs(t, mediaserver.HTTPErr(err), httpresponse.ErrNotFound)
}
