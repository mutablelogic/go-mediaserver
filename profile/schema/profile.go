package schema

import (
	"net/url"
	"strconv"
	"time"

	// Packages
	gomedia "github.com/mutablelogic/go-media"
	types "github.com/mutablelogic/go-server/pkg/types"
)

////////////////////////////////////////////////////////////////////////////////
// TYPES

// ProfileMeta is what can be changed of a saved profile: how a file is made, and how
// its streams are encoded. A file has no stream of a type which isn't set.
type ProfileMeta struct {
	Description string                   `json:"description,omitempty" help:"What the profile is for." example:"MP4 for browsers"`
	Output      gomedia.Output           `json:"output" help:"Format of the file."`
	Video       *gomedia.VideoProfile    `json:"video,omitempty" help:"How video is encoded."`
	Audio       *gomedia.AudioProfile    `json:"audio,omitempty" help:"How audio is encoded."`
	Subtitle    *gomedia.SubtitleProfile `json:"subtitle,omitempty" help:"How subtitles are encoded."`
}

// Profile is a saved profile, which is known by its name
type Profile struct {
	Name   string `json:"name" help:"Unique name of the profile." example:"web-720p"`
	Serial uint64 `json:"serial" help:"Incremented each time the profile is updated. To update or delete it needs the serial of the profile which was read." example:"1"`
	ProfileMeta
	CreatedAt  time.Time  `json:"created_at" help:"When the profile was created."`
	ModifiedAt *time.Time `json:"modified_at,omitempty" help:"When the profile was last updated, if it has been."`
}

// ProfileCreateRequest is a new profile to save
type ProfileCreateRequest struct {
	Name string `json:"name" help:"Unique name of the profile, which starts with a letter, and has up to 64 letters, digits, hyphens and underscores." example:"web-720p"`
	ProfileMeta
}

// ProfileSerialRequest is which version of a profile to update or delete
type ProfileSerialRequest struct {
	Serial uint64 `json:"serial" help:"Serial of the profile which was read." example:"1"`
}

// ProfileListRequest is which saved profiles to list
type ProfileListRequest struct {
	types.OffsetLimit
}

// ProfileList is a page of saved profiles, and the count of all of them
type ProfileList struct {
	ProfileListRequest
	Count uint64    `json:"count" help:"Number of profiles, before the offset and limit."`
	Body  []Profile `json:"body" help:"List of profiles."`
}

////////////////////////////////////////////////////////////////////////////////
// PUBLIC METHODS

// Query returns the request as the query of a URL
func (r ProfileSerialRequest) Query() url.Values {
	return url.Values{"serial": {strconv.FormatUint(r.Serial, 10)}}
}

// Query returns the request as the query of a URL, without the values which
// aren't set
func (r ProfileListRequest) Query() url.Values {
	values := url.Values{}
	r.OffsetLimit.Query(values)
	return values
}
