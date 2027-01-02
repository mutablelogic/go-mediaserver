// Package sqlite keeps saved profiles in a SQLite database, which is a file, or is in
// memory
package sqlite

import (
	"context"
	"errors"
	"strings"

	// Packages
	gomedia "github.com/mutablelogic/go-media"
	profile "github.com/mutablelogic/go-mediaserver/profile/schema"
	store "github.com/mutablelogic/go-mediaserver/profile/store"
	schema "github.com/mutablelogic/go-mediaserver/profile/store/sqlite/schema"
	types "github.com/mutablelogic/go-server/pkg/types"
	sqlite "github.com/mutablelogic/go-sqlite"
	ncruces "github.com/mutablelogic/go-sqlite/ncruces"
	trace "go.opentelemetry.io/otel/trace"
)

///////////////////////////////////////////////////////////////////////////////
// TYPES

// Store keeps saved profiles in a SQLite database
type Store struct {
	conn sqlite.PoolConn // With the schema's queries
}

// Opt is an option for the store
type Opt func(*opts) error

type opts struct {
	db []sqlite.Opt
}

var _ store.Store = (*Store)(nil)

///////////////////////////////////////////////////////////////////////////////
// GLOBALS

// Memory is the path of a database which is in memory, until it's closed
const Memory = sqlite.Memory

///////////////////////////////////////////////////////////////////////////////
// LIFECYCLE

// New opens the store in a database file, such as "/data/profile.db", which is created
// when it doesn't exist, or in Memory. Close it once it isn't used any more.
func New(ctx context.Context, path string, opt ...Opt) (*Store, error) {
	var o opts
	for _, fn := range opt {
		if err := fn(&o); err != nil {
			return nil, err
		}
	}
	if strings.TrimSpace(path) == "" {
		return nil, gomedia.ErrBadParameter.With("the profile store needs a path")
	}
	queries, err := schema.NewQueries()
	if err != nil {
		return nil, err
	}
	pool, err := ncruces.Open(ctx, path, o.db...)
	if err != nil {
		return nil, err
	}
	if err := schema.Create(ctx, pool); err != nil {
		return nil, errors.Join(err, pool.Close())
	}
	return &Store{conn: pool.WithQueries(queries).(sqlite.PoolConn)}, nil
}

// WithTracer sets the OTEL tracer for the store's queries, or nil
func WithTracer(tracer trace.Tracer) Opt {
	return func(o *opts) error {
		if tracer != nil {
			o.db = append(o.db, sqlite.WithTracer(tracer))
		}
		return nil
	}
}

// WithBroadcaster sets the broadcaster which changes to profiles are published to, once
// they're committed, as those of schema.SchemaName and schema.ProfileTable. A change's
// row is the database's number for it, rather than the profile's name.
func WithBroadcaster(b sqlite.Publisher) Opt {
	return func(o *opts) error {
		if b == nil {
			return gomedia.ErrBadParameter.With("missing broadcaster")
		}
		o.db = append(o.db, sqlite.WithBroadcaster(b, profile.ProfileTable), sqlite.WithSchemaName(profile.SchemaName))
		return nil
	}
}

// Close closes the database
func (s *Store) Close() error {
	return s.conn.Close()
}

///////////////////////////////////////////////////////////////////////////////
// PUBLIC METHODS

// List returns a page of profiles, which has 100 at most
func (s *Store) List(ctx context.Context, req profile.ProfileListRequest) (*profile.ProfileList, error) {
	if req.Limit == nil || *req.Limit > schema.ListLimit {
		req.Limit = types.Ptr(uint64(schema.ListLimit))
	}
	result := schema.ProfileList{ProfileListRequest: req, Body: []profile.Profile{}}
	if err := s.conn.List(ctx, &result, schema.ProfileListRequest(req)); err != nil {
		return nil, err
	}
	result.Clamp(result.Count)
	return types.Ptr(profile.ProfileList(result)), nil
}

func (s *Store) Get(ctx context.Context, name string) (*profile.Profile, error) {
	var result schema.Profile
	if err := s.conn.Get(ctx, &result, schema.ProfileName(name)); err != nil {
		return nil, err
	}
	return types.Ptr(profile.Profile(result)), nil
}

func (s *Store) Create(ctx context.Context, name string, meta profile.ProfileMeta) (*profile.Profile, error) {
	if strings.TrimSpace(name) == "" {
		return nil, gomedia.ErrBadParameter.With("a profile needs a name")
	}
	var result schema.Profile
	if err := s.conn.Insert(ctx, &result, schema.ProfileInsert{Name: name, ProfileMeta: meta}); errors.Is(err, sqlite.ErrConflict) {
		return nil, sqlite.ErrConflict.Withf("profile %q exists", name)
	} else if err != nil {
		return nil, err
	}
	return types.Ptr(profile.Profile(result)), nil
}

func (s *Store) Update(ctx context.Context, name string, serial uint64, meta profile.ProfileMeta) (*profile.Profile, error) {
	return s.change(ctx, name, func(conn sqlite.Conn, result *schema.Profile) error {
		return conn.Update(ctx, result, schema.ProfileSerial{Name: name, Serial: serial}, schema.ProfileUpdate(meta))
	})
}

func (s *Store) Delete(ctx context.Context, name string, serial uint64) (*profile.Profile, error) {
	return s.change(ctx, name, func(conn sqlite.Conn, result *schema.Profile) error {
		return conn.Delete(ctx, result, schema.ProfileSerial{Name: name, Serial: serial})
	})
}

///////////////////////////////////////////////////////////////////////////////
// PRIVATE METHODS

// change calls a function which updates or deletes a profile of a serial, in a
// transaction, so that when there's none, it's known whether there's one of another
func (s *Store) change(ctx context.Context, name string, fn func(sqlite.Conn, *schema.Profile) error) (*profile.Profile, error) {
	var result schema.Profile
	if err := s.conn.Tx(ctx, func(conn sqlite.Conn) error {
		err := fn(conn, &result)
		if !errors.Is(err, sqlite.ErrNotFound) {
			return err
		}
		var stored schema.Profile
		if err := conn.Get(ctx, &stored, schema.ProfileName(name)); err != nil {
			return err
		}
		return sqlite.ErrConflict.Withf("profile %q was updated, and has serial %d", name, stored.Serial)
	}); err != nil {
		return nil, err
	}
	return types.Ptr(profile.Profile(result)), nil
}
