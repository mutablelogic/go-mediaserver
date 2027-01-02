//go:build !client

package main

import (
	"context"

	// Packages
	profile "github.com/mutablelogic/go-mediaserver/profile"
	profilecmd "github.com/mutablelogic/go-mediaserver/profile/cmd"
	server "github.com/mutablelogic/go-server"
	broadcaster "github.com/mutablelogic/go-server/broadcaster"
	broadcastercmd "github.com/mutablelogic/go-server/broadcaster/cmd"
	broadcasterhandler "github.com/mutablelogic/go-server/broadcaster/httphandler"
	servercmd "github.com/mutablelogic/go-server/pkg/cmd"
	httprouter "github.com/mutablelogic/go-server/pkg/httprouter"
	errgroup "golang.org/x/sync/errgroup"
)

///////////////////////////////////////////////////////////////////////////////
// TYPES

// CLI is the server and its client. The server is left out with the "client"
// tag, as it needs FFmpeg.
type CLI struct {
	ServerCommands
	Profile     profilecmd.ClientCommands     `embed:""`
	Broadcaster broadcastercmd.ClientCommands `embed:""`
}

type ServerCommands struct {
	RunServer RunServer `cmd:"" name:"run" help:"Run the server." group:"SERVER"`
	servercmd.OpenAPICommands
}

type RunServer struct {
	Broadcaster broadcastercmd.Flags `embed:""`
	Profile     profilecmd.Flags     `embed:""`
	servercmd.RunServer
}

///////////////////////////////////////////////////////////////////////////////
// COMMANDS

// Run runs the server, with its modules, which publish their changes to the
// broadcaster, until it's stopped
func (runner *RunServer) Run(ctx server.Cmd) error {
	ctx.Logger().InfoContext(ctx.Context(), "starting server", "name", ctx.Name(), "version", ctx.Version())
	return runner.withBroadcaster(ctx, func(ctx server.Cmd, b *broadcaster.Broadcaster) error {
		return runner.Profile.WithProfileManager(ctx, &runner.RunServer, func(ctx server.Cmd, _ *profile.Manager) error {
			return runner.RunServer.Run(ctx)
		}, profile.WithBroadcaster(b))
	})
}

///////////////////////////////////////////////////////////////////////////////
// PRIVATE METHODS

// withBroadcaster creates the broadcaster which the modules publish their changes
// to, registers its HTTP API with the server, and calls the function with it. The
// broadcaster runs until the function returns, or the command's context is
// cancelled, which ends the streams of its changes.
func (runner *RunServer) withBroadcaster(ctx server.Cmd, fn func(server.Cmd, *broadcaster.Broadcaster) error) error {
	return runner.Broadcaster.WithBroadcaster(ctx, &runner.RunServer, func(b *broadcaster.Broadcaster) error {
		// Redoc doesn't show a tag which isn't in a group
		runner.RunServer.Register(func(router *httprouter.Router) error {
			router.Spec().AddTagGroup("Server", broadcasterhandler.Tag)
			return nil
		})

		// Run the broadcaster, and the function, until one of them stops
		group, errctx := errgroup.WithContext(ctx.Context())
		runctx, cancel := context.WithCancel(errctx)
		group.Go(func() error {
			return b.Run(runctx)
		})
		group.Go(func() error {
			defer cancel()
			return fn(ctx.WithContext(errctx), b)
		})
		return group.Wait()
	})
}
