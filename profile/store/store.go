// Package store is where saved profiles are kept
package store

import (
	"context"

	// Packages
	schema "github.com/mutablelogic/go-mediaserver/profile/schema"
)

////////////////////////////////////////////////////////////////////////////////
// TYPES

// Store keeps saved profiles, by their names. It doesn't check that FFmpeg can use
// them, as which codecs there are depends on the server. Each profile has a serial,
// which is incremented each time it's updated, so to update or delete one which was
// updated elsewhere is a conflict. It's safe to use from more than one goroutine.
//
// Errors are the store's own, which mediaserver.HTTPErr translates to those below.
type Store interface {
	// List returns a page of profiles, in the order of their names, and the count
	// of all of them
	List(ctx context.Context, req schema.ProfileListRequest) (*schema.ProfileList, error)

	// Get returns a profile. Returns httpresponse.ErrNotFound when there's none with
	// the name.
	Get(ctx context.Context, name string) (*schema.Profile, error)

	// Create stores a new profile, and returns it with when it was created, and serial
	// 1. Returns httpresponse.ErrConflict when there's one with the name.
	Create(ctx context.Context, name string, meta schema.ProfileMeta) (*schema.Profile, error)

	// Update replaces everything but a profile's name and when it was created, when
	// the serial is the stored one, and returns it with when it was modified, and the
	// next serial. Returns httpresponse.ErrNotFound when there's none with the name, and
	// httpresponse.ErrConflict when it was updated elsewhere.
	Update(ctx context.Context, name string, serial uint64, meta schema.ProfileMeta) (*schema.Profile, error)

	// Delete removes a profile, when the serial is the stored one, and returns it as it
	// was. Returns httpresponse.ErrNotFound when there's none with the name, and
	// httpresponse.ErrConflict when it was updated elsewhere.
	Delete(ctx context.Context, name string, serial uint64) (*schema.Profile, error)
}
