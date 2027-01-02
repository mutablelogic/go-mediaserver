package httpclient_test

import (
	"encoding/json"
	"errors"
	"net/http"
	"testing"

	// Packages
	gomedia "github.com/mutablelogic/go-media"
	profile "github.com/mutablelogic/go-mediaserver/profile"
	schema "github.com/mutablelogic/go-mediaserver/profile/schema"
	test "github.com/mutablelogic/go-mediaserver/test"
	httpresponse "github.com/mutablelogic/go-server/pkg/httpresponse"
	types "github.com/mutablelogic/go-server/pkg/types"
	assert "github.com/stretchr/testify/assert"
	require "github.com/stretchr/testify/require"
)

// assertStatus checks that an error is the server's, with the status
func assertStatus(t *testing.T, status int, err error) {
	t.Helper()
	response, ok := errors.AsType[httpresponse.ErrResponse](err)
	if assert.True(t, ok, "%v", err) {
		assert.Equal(t, status, response.Code, err)
	}
}

func Test_Profile_001(t *testing.T) {
	// A profile is created, read, listed, updated and deleted, with its options
	client := test.NewProfileClient(t, profile.WithStore(test.NewProfileStore(t)))
	meta := schema.ProfileMeta{
		Description: "MP4 for browsers",
		Output:      gomedia.Output{Format: "mp4", Opts: json.RawMessage(`{"movflags":"faststart"}`)},
		Video:       &gomedia.VideoProfile{Name: "mpeg4", ProfileMetaVideo: gomedia.ProfileMetaVideo{Height: types.Ptr(uint64(720))}},
		Audio:       &gomedia.AudioProfile{Name: "aac", Opts: json.RawMessage(`{"aac_coder":"fast"}`)},
	}
	created, err := client.CreateProfile(t.Context(), "web", meta)
	require.NoError(t, err)
	assert.Equal(t, "web", created.Name)
	assert.EqualValues(t, 1, created.Serial)
	_, err = client.CreateProfile(t.Context(), "audio", schema.ProfileMeta{Output: meta.Output, Audio: meta.Audio})
	require.NoError(t, err)

	got, err := client.GetProfile(t.Context(), "web")
	require.NoError(t, err)
	assert.Equal(t, created, got)
	assert.Equal(t, types.Ptr(uint64(720)), got.Video.Height)
	assert.JSONEq(t, `{"aac_coder":"fast"}`, string(got.Audio.Opts))

	// A page of the list
	var req schema.ProfileListRequest
	req.Offset, req.Limit = 1, types.Ptr(uint64(1))
	list, err := client.ListProfiles(t.Context(), req)
	require.NoError(t, err)
	assert.EqualValues(t, 2, list.Count)
	if assert.Len(t, list.Body, 1) {
		assert.JSONEq(t, types.Stringify(created), types.Stringify(list.Body[0])) // Options are indented more in a list
	}

	// The settings are replaced, when the serial is that of the profile
	meta.Audio = nil
	updated, err := client.UpdateProfile(t.Context(), "web", created.Serial, meta)
	require.NoError(t, err)
	assert.Nil(t, updated.Audio)
	assert.EqualValues(t, 2, updated.Serial)
	_, err = client.UpdateProfile(t.Context(), "web", created.Serial, meta)
	assertStatus(t, http.StatusConflict, err)
	_, err = client.DeleteProfile(t.Context(), "web", created.Serial)
	assertStatus(t, http.StatusConflict, err)

	deleted, err := client.DeleteProfile(t.Context(), "web", updated.Serial)
	require.NoError(t, err)
	assert.Equal(t, updated, deleted)
	_, err = client.GetProfile(t.Context(), "web")
	assertStatus(t, http.StatusNotFound, err)
}

func Test_Profile_002(t *testing.T) {
	// What's wrong is the server's error
	client := test.NewProfileClient(t, profile.WithStore(test.NewProfileStore(t)))
	meta := schema.ProfileMeta{Output: gomedia.Output{Format: "mp4"}, Audio: &gomedia.AudioProfile{Name: "aac"}}
	_, err := client.CreateProfile(t.Context(), "web", meta)
	require.NoError(t, err)
	_, err = client.CreateProfile(t.Context(), "web", meta)
	assertStatus(t, http.StatusConflict, err)
	_, err = client.CreateProfile(t.Context(), "a b", meta)
	assertStatus(t, http.StatusBadRequest, err)
	_, err = client.CreateProfile(t.Context(), "", meta)
	assertStatus(t, http.StatusBadRequest, err)
	_, err = client.CreateProfile(t.Context(), "other", schema.ProfileMeta{Output: meta.Output, Audio: &gomedia.AudioProfile{Name: "abacus"}})
	assertStatus(t, http.StatusBadRequest, err)
	assert.ErrorContains(t, err, "abacus")
	_, err = client.UpdateProfile(t.Context(), "web", 1, schema.ProfileMeta{})
	assertStatus(t, http.StatusBadRequest, err)
	_, err = client.UpdateProfile(t.Context(), "abacus", 1, meta)
	assertStatus(t, http.StatusNotFound, err)
	_, err = client.DeleteProfile(t.Context(), "abacus", 1)
	assertStatus(t, http.StatusNotFound, err)

	// It needs a serial, and a name
	_, err = client.UpdateProfile(t.Context(), "web", 0, meta)
	assertStatus(t, http.StatusBadRequest, err)
	_, err = client.DeleteProfile(t.Context(), "web", 0)
	assertStatus(t, http.StatusBadRequest, err)
	_, err = client.GetProfile(t.Context(), "")
	assert.ErrorIs(t, err, httpresponse.ErrBadRequest)

	// Without a store, there are no saved profiles
	_, err = test.NewProfileClient(t).ListProfiles(t.Context(), schema.ProfileListRequest{})
	assertStatus(t, http.StatusNotImplemented, err)
}
