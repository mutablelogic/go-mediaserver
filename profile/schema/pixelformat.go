package schema

import (
	// Packages
	profile "github.com/mutablelogic/go-media/profile"
	types "github.com/mutablelogic/go-server/pkg/types"
)

////////////////////////////////////////////////////////////////////////////////
// TYPES

type PixelFormatListRequest struct {
	types.OffsetLimit
	profile.PixelFormatListRequest
}

type PixelFormatList struct {
	PixelFormatListRequest
	Count uint64                  `json:"count" help:"Number of pixel formats which match, before the offset and limit."`
	Body  profile.PixelFormatList `json:"body" help:"List of pixel formats."`
}
