package schema_test

import (
	"encoding/json"
	"testing"

	// Packages
	schema "github.com/mutablelogic/go-mediaserver/profile/schema"
	assert "github.com/stretchr/testify/assert"
	require "github.com/stretchr/testify/require"
)

func Test_Profile_001(t *testing.T) {
	// The JSON of a profile is the same once it's been read
	const data = `{"name":"web-720p","serial":2,"description":"MP4 for browsers",
		"output":{"format":"mp4","options":{"movflags":"faststart"}},
		"video":{"codec":"h264","hardware":"auto","width":1280,"height":720,"color_space":"bt709","options":{"libx264":{"crf":22}}},
		"audio":{"codec":"aac","audio_bitrate":128000,"channel_layout":"stereo"},
		"created_at":"2027-01-02T15:04:05Z"}`
	var profile schema.Profile
	require.NoError(t, json.Unmarshal([]byte(data), &profile))
	assert.Equal(t, "web-720p", profile.Name)
	assert.Equal(t, uint64(2), profile.Serial)
	assert.Equal(t, uint64(1280), *profile.Video.Width)
	assert.Nil(t, profile.Subtitle)

	got, err := json.Marshal(profile)
	require.NoError(t, err)
	assert.JSONEq(t, data, string(got))
}
