//go:build !client

package cmd

import (
	"context"

	// Packages
	profile "github.com/mutablelogic/go-mediaserver/profile"
	httphandler "github.com/mutablelogic/go-mediaserver/profile/httphandler"
	server "github.com/mutablelogic/go-server"
	cmd "github.com/mutablelogic/go-server/pkg/cmd"
	httprouter "github.com/mutablelogic/go-server/pkg/httprouter"
	errgroup "golang.org/x/sync/errgroup"
)

///////////////////////////////////////////////////////////////////////////////
// TYPES

// Flags are the flags of the profile manager
type Flags struct{}

///////////////////////////////////////////////////////////////////////////////
// PUBLIC METHODS

// WithProfileManager creates the profile manager with the options, registers its HTTP API with
// the server, when it isn't nil, and calls the function with the manager. The
// manager runs until the function returns, and the function's context is
// cancelled if the manager stops with an error.
func (flags *Flags) WithProfileManager(ctx server.Cmd, runner *cmd.RunServer, fn func(server.Cmd, *profile.Manager) error, opts ...profile.Opt) error {
	manager, err := profile.New(append([]profile.Opt{profile.WithTracer(ctx.Tracer())}, opts...)...)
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
