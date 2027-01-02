package profile_test

import (
	"encoding/json"
	"net/http"
	"testing"

	// Packages
	gomedia "github.com/mutablelogic/go-media"
	mediaserver "github.com/mutablelogic/go-mediaserver"
	profile "github.com/mutablelogic/go-mediaserver/profile"
	schema "github.com/mutablelogic/go-mediaserver/profile/schema"
	test "github.com/mutablelogic/go-mediaserver/test"
	httpresponse "github.com/mutablelogic/go-server/pkg/httpresponse"
	assert "github.com/stretchr/testify/assert"
	require "github.com/stretchr/testify/require"
)

// newProfileStore returns a manager with an empty store
func newProfileStore(t *testing.T) *profile.Manager {
	t.Helper()
	return test.NewProfileManager(t, profile.WithStore(test.NewProfileStore(t)))
}

func profileMeta(t *testing.T, data string) schema.ProfileMeta {
	t.Helper()
	var meta schema.ProfileMeta
	require.NoError(t, json.Unmarshal([]byte(data), &meta))
	return meta
}

func Test_Profile_001(t *testing.T) {
	// A profile is created, read, listed, updated and deleted
	manager := newProfileStore(t)
	meta := profileMeta(t, `{"output":{"format":"mp4","options":{"movflags":"faststart"}},
		"video":{"codec":"mpeg4","width":1280,"height":720,"options":{"g":50}},"audio":{"codec":"aac","options":{"aac_coder":"fast"}}}`)
	created, err := manager.CreateProfile(t.Context(), "web-720p", meta)
	require.NoError(t, err)
	assert.Equal(t, meta, created.ProfileMeta) // As it was given
	_, err = manager.CreateProfile(t.Context(), "web-720p", meta)
	assert.ErrorIs(t, mediaserver.HTTPErr(err), httpresponse.ErrConflict)

	got, err := manager.GetProfile(t.Context(), "web-720p")
	require.NoError(t, err)
	assert.Equal(t, created, got)
	list, err := manager.ListProfiles(t.Context(), schema.ProfileListRequest{})
	require.NoError(t, err)
	assert.EqualValues(t, 1, list.Count)
	assert.Equal(t, []schema.Profile{*created}, list.Body)

	// An update is checked too, and doesn't change the profile when it isn't valid
	_, err = manager.UpdateProfile(t.Context(), "web-720p", created.Serial, schema.ProfileMeta{})
	assert.ErrorIs(t, err, gomedia.ErrBadParameter)
	meta.Audio = nil
	updated, err := manager.UpdateProfile(t.Context(), "web-720p", created.Serial, meta)
	require.NoError(t, err)
	assert.Nil(t, updated.Audio)

	_, err = manager.DeleteProfile(t.Context(), "web-720p", created.Serial)
	assert.ErrorIs(t, mediaserver.HTTPErr(err), httpresponse.ErrConflict)
	_, err = manager.DeleteProfile(t.Context(), "web-720p", updated.Serial)
	require.NoError(t, err)
	_, err = manager.GetProfile(t.Context(), "web-720p")
	assert.ErrorIs(t, mediaserver.HTTPErr(err), httpresponse.ErrNotFound)
}

func Test_Profile_002(t *testing.T) {
	// What FFmpeg can use is saved, and what it can't is a bad request which says why
	manager := newProfileStore(t)
	for name, test := range map[string]struct{ meta, err string }{
		"audio":      {`{"output":{"format":"mp3"},"audio":{"codec":"mp2","audio_bitrate":128000}}`, `audio: format "mp3" can't have codec "mp2"`},
		"wav":        {`{"output":{"format":"wav"},"audio":{"codec":"pcm_s16le","sample_rate":48000,"channel_layout":"stereo"}}`, ""},
		"subtitle":   {`{"output":{"format":"mp4"},"subtitle":{"codec":"mov_text","options":{"height":720}}}`, ""},
		"family":     {`{"output":{"format":"matroska"},"video":{"codec":"mpeg4","hardware":"auto","video_bitrate":2000000}}`, ""},
		"elsewhere":  {`{"output":{"format":"mp4"},"video":{"codec":"mpeg4","hardware":"auto","options":{"mpeg4_abacus":{"beads":10}}}}`, ""},
		"no streams": {`{"output":{"format":"mp4"}}`, "needs video, audio or subtitles"},
		"no format":  {`{"audio":{"codec":"aac"}}`, "output: "},
		"format":     {`{"output":{"format":"abacus"},"audio":{"codec":"aac"}}`, `output: bad parameter: output format "abacus"`},
		"codec":      {`{"output":{"format":"mp4"},"audio":{"codec":"abacus"}}`, `audio: bad parameter: codec "abacus"`},
		"type":       {`{"output":{"format":"mp4"},"video":{"codec":"aac"}}`, "video: "},
		"container":  {`{"output":{"format":"mp3"},"video":{"codec":"mpeg4"}}`, `video: format "mp3" can't have codec "mpeg4"`},
		"layout":     {`{"output":{"format":"mp4"},"audio":{"codec":"aac","channel_layout":"abacus"}}`, "audio: "},
		"pixels":     {`{"output":{"format":"mp4"},"video":{"codec":"mpeg4","pixel_format":"abacus"}}`, "video: "},
		"hardware":   {`{"output":{"format":"mp4"},"video":{"codec":"mpeg4","hardware":"abacus"}}`, "video: "},
		"option":     {`{"output":{"format":"mp4"},"audio":{"codec":"aac","options":{"abacus":1}}}`, `audio: bad parameter: option "abacus"`},
		"value":      {`{"output":{"format":"mp4"},"audio":{"codec":"aac","options":{"aac_coder":"abacus"}}}`, `"aac_coder"`},
		"null":       {`{"output":{"format":"mp4"},"audio":{"codec":"aac","options":{"aac_coder":null}}}`, `"aac_coder" has no value`},
		"subtitles":  {`{"output":{"format":"mp4"},"subtitle":{"codec":"mov_text","options":{"abacus":1}}}`, "subtitle: "},
		"muxer":      {`{"output":{"format":"mp4","options":{"movflag":"faststart"}},"audio":{"codec":"aac"}}`, `output: bad parameter: option "movflag"`},
		"flag":       {`{"output":{"format":"mp4","options":{"movflags":"abacus"}},"audio":{"codec":"aac"}}`, `"movflags"`},
		"not opts":   {`{"output":{"format":"mp4"},"audio":{"codec":"aac","options":[1]}}`, "audio: "},
	} {
		t.Run(name, func(t *testing.T) {
			_, err := manager.CreateProfile(t.Context(), "a", profileMeta(t, test.meta))
			if test.err == "" {
				require.NoError(t, err)
				_, err = manager.DeleteProfile(t.Context(), "a", 1)
				assert.NoError(t, err)
				return
			}
			assert.ErrorContains(t, err, test.err)
			assert.ErrorIs(t, mediaserver.HTTPErr(err), httpresponse.Err(http.StatusBadRequest))
			_, err = manager.GetProfile(t.Context(), "a")
			assert.ErrorIs(t, mediaserver.HTTPErr(err), httpresponse.ErrNotFound)
		})
	}
}

func Test_Profile_003(t *testing.T) {
	// Names can be in a URL
	manager := newProfileStore(t)
	meta := profileMeta(t, `{"output":{"format":"mp4"},"audio":{"codec":"aac"}}`)
	for _, name := range []string{"", " ", "a b", "a/b", "720p", "é", "a.b"} {
		_, err := manager.CreateProfile(t.Context(), name, meta)
		assert.ErrorIs(t, err, gomedia.ErrBadParameter, "%q", name)
	}

	// Without a store, there are no saved profiles
	manager = test.NewProfileManager(t)
	_, err := manager.ListProfiles(t.Context(), schema.ProfileListRequest{})
	assert.ErrorIs(t, err, gomedia.ErrNotImplemented)
	_, err = manager.CreateProfile(t.Context(), "a", meta)
	assert.ErrorIs(t, err, gomedia.ErrNotImplemented)
	_, err = profile.New(profile.WithStore(nil))
	assert.ErrorIs(t, err, gomedia.ErrBadParameter)
}
