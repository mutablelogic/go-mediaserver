// Package schema is the schema of the SQLite store of profiles: its tables, its
// queries, and the types which are read from and written to them
package schema

import (
	"context"
	_ "embed"
	"strings"

	// Packages
	gomedia "github.com/mutablelogic/go-media"
	sqlite "github.com/mutablelogic/go-sqlite"
)

///////////////////////////////////////////////////////////////////////////////
// GLOBALS

const (
	// Version is the version of the schema, which is the database's user_version
	Version = 1

	// ListLimit is the most profiles which are listed at once
	ListLimit = 100
)

var (
	//go:embed objects.sql
	objects string

	//go:embed queries.sql
	queries string
)

///////////////////////////////////////////////////////////////////////////////
// PUBLIC FUNCTIONS

// Create creates the schema, in a transaction, when the database doesn't have one. A
// database whose schema is newer is an error.
func Create(ctx context.Context, conn sqlite.Conn) error {
	objects, err := sqlite.NewQueries(strings.NewReader(objects))
	if err != nil {
		return err
	}
	return conn.Tx(ctx, func(conn sqlite.Conn) error {
		version, err := sqlite.Version(ctx, conn)
		if err != nil {
			return err
		} else if version > Version {
			return gomedia.ErrNotImplemented.Withf("the profile store's schema version %d is newer than %d", version, Version)
		} else if version == Version {
			return nil
		}
		for _, key := range objects.Keys() {
			if err := conn.With(sqlite.TraceSpanNameArg, key).Exec(ctx, objects.Query(key)); err != nil {
				return err
			}
		}
		return sqlite.SetVersion(ctx, conn, Version)
	})
}

// NewQueries returns the queries, which a connection is bound to, so that the types'
// selectors and writers can use them
func NewQueries() (*sqlite.Queries, error) {
	return sqlite.NewQueries(strings.NewReader(queries))
}
