//go:build !client

package cmd

import (
	"context"
	"errors"
	"path/filepath"

	// Packages
	profile "github.com/mutablelogic/go-mediaserver/profile"
	httphandler "github.com/mutablelogic/go-mediaserver/profile/httphandler"
	sqlite "github.com/mutablelogic/go-mediaserver/profile/store/sqlite"
	server "github.com/mutablelogic/go-server"
	broadcaster "github.com/mutablelogic/go-server/broadcaster"
	cmd "github.com/mutablelogic/go-server/pkg/cmd"
	httprouter "github.com/mutablelogic/go-server/pkg/httprouter"
	errgroup "golang.org/x/sync/errgroup"
)

///////////////////////////////////////////////////////////////////////////////
// TYPES

// Flags are the flags of the profile manager
type Flags struct{}

///////////////////////////////////////////////////////////////////////////////
// GLOBALS

// profileDB is the database in the command's data folder which the saved
// profiles are in
const profileDB = "profile.db"

///////////////////////////////////////////////////////////////////////////////
// PUBLIC METHODS

// WithProfileManager creates the profile manager, which stores the saved profiles
// in the command's data folder, and publishes changes to the broadcaster. It registers
// its HTTP API with the server, when it isn't nil, and calls the function with the
// manager. The manager runs until the function returns, and the function's context is
// cancelled if the manager stops with an error.
func (flags *Flags) WithProfileManager(ctx server.Cmd, runner *cmd.RunServer, b *broadcaster.Broadcaster, fn func(server.Cmd, *profile.Manager) error) (err error) {
	data, err := ctx.DataDir()
	if err != nil {
		return err
	}
	store, err := sqlite.New(ctx.Context(), filepath.Join(data, profileDB), sqlite.WithTracer(ctx.Tracer()), sqlite.WithBroadcaster(b))
	if err != nil {
		return err
	}
	defer func() { err = errors.Join(err, store.Close()) }()
	manager, err := profile.New(profile.WithTracer(ctx.Tracer()), profile.WithBroadcaster(b), profile.WithStore(store))
	if err != nil {
		return err
	}

	// The manager's HTTP API
	if runner != nil {
		runner.Register(func(router *httprouter.Router) error {
			ctx.Logger().DebugContext(ctx.Context(), "registering profile handlers")
			return httphandler.RegisterHandlers(manager, router)
		})
	}

	// Run the manager, and the function, until one of them stops
	group, errctx := errgroup.WithContext(ctx.Context())
	runctx, cancel := context.WithCancel(errctx)
	group.Go(func() error {
		return manager.Run(runctx, ctx.Logger())
	})
	group.Go(func() error {
		defer cancel()
		return fn(ctx.WithContext(errctx), manager)
	})
	return group.Wait()
}
