package profile

import (
	"context"

	// Packages
	otel "github.com/mutablelogic/go-client/pkg/otel"
	gomedia "github.com/mutablelogic/go-media"
	schema "github.com/mutablelogic/go-mediaserver/profile/schema"
	store "github.com/mutablelogic/go-mediaserver/profile/store"
	types "github.com/mutablelogic/go-server/pkg/types"
	attribute "go.opentelemetry.io/otel/attribute"
)

////////////////////////////////////////////////////////////////////////////////
// PUBLIC METHODS

// ListProfiles returns a page of saved profiles, in the order of their names, and the
// count of all of them
func (manager *Manager) ListProfiles(ctx context.Context, req schema.ProfileListRequest) (_ *schema.ProfileList, err error) {
	ctx, endSpan := otel.StartSpan(manager.tracer, ctx, "ListProfiles",
		attribute.String("arg.req", types.Stringify(req)),
	)
	defer func() { endSpan(err) }()
	store, err := manager.profiles()
	if err != nil {
		return nil, err
	}
	return store.List(ctx, req)
}

// GetProfile returns a saved profile by its name
func (manager *Manager) GetProfile(ctx context.Context, name string) (_ *schema.Profile, err error) {
	ctx, endSpan := otel.StartSpan(manager.tracer, ctx, "GetProfile",
		attribute.String("arg.name", name),
	)
	defer func() { endSpan(err) }()
	store, err := manager.profiles()
	if err != nil {
		return nil, err
	}
	return store.Get(ctx, name)
}

// CreateProfile saves a new profile, once it's checked that FFmpeg can use it. Its name
// starts with a letter, and has up to 64 letters, digits, hyphens and underscores. It's a
// conflict when there's one with the name.
func (manager *Manager) CreateProfile(ctx context.Context, name string, meta schema.ProfileMeta) (_ *schema.Profile, err error) {
	ctx, endSpan := otel.StartSpan(manager.tracer, ctx, "CreateProfile",
		attribute.String("arg.name", name),
		attribute.String("arg.meta", types.Stringify(meta)),
	)
	defer func() { endSpan(err) }()
	store, err := manager.profiles()
	if err != nil {
		return nil, err
	} else if !types.IsIdentifier(name) {
		return nil, gomedia.ErrBadParameter.Withf("name %q must start with a letter, and have up to 64 letters, digits, hyphens and underscores", name)
	} else if err := validate(meta); err != nil {
		return nil, err
	}
	return store.Create(ctx, name, meta)
}

// UpdateProfile replaces the description and settings of a saved profile, once it's
// checked that FFmpeg can use them. The serial is that of the profile which was read, and
// it's a conflict when it was updated since.
func (manager *Manager) UpdateProfile(ctx context.Context, name string, serial uint64, meta schema.ProfileMeta) (_ *schema.Profile, err error) {
	ctx, endSpan := otel.StartSpan(manager.tracer, ctx, "UpdateProfile",
		attribute.String("arg.name", name),
		attribute.Int64("arg.serial", int64(serial)),
		attribute.String("arg.meta", types.Stringify(meta)),
	)
	defer func() { endSpan(err) }()
	store, err := manager.profiles()
	if err != nil {
		return nil, err
	} else if err := validate(meta); err != nil {
		return nil, err
	}
	return store.Update(ctx, name, serial, meta)
}

// DeleteProfile deletes a saved profile, and returns it as it was. The serial is that of
// the profile which was read, and it's a conflict when it was updated since.
func (manager *Manager) DeleteProfile(ctx context.Context, name string, serial uint64) (_ *schema.Profile, err error) {
	ctx, endSpan := otel.StartSpan(manager.tracer, ctx, "DeleteProfile",
		attribute.String("arg.name", name),
		attribute.Int64("arg.serial", int64(serial)),
	)
	defer func() { endSpan(err) }()
	store, err := manager.profiles()
	if err != nil {
		return nil, err
	}
	return store.Delete(ctx, name, serial)
}

////////////////////////////////////////////////////////////////////////////////
// PRIVATE METHODS

// profiles returns the store of saved profiles
func (manager *Manager) profiles() (store.Store, error) {
	if manager.store == nil {
		return nil, gomedia.ErrNotImplemented.With("there's no store of profiles")
	}
	return manager.store, nil
}
