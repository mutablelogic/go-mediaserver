//go:build client

package main

import (
	// Packages
	profilecmd "github.com/mutablelogic/go-mediaserver/profile/cmd"
	broadcastercmd "github.com/mutablelogic/go-server/broadcaster/cmd"
)

///////////////////////////////////////////////////////////////////////////////
// TYPES

// CLI is the client, without the commands which run a server, so it doesn't
// need FFmpeg. It's built with the "client" tag.
type CLI struct {
	Profile     profilecmd.ClientCommands     `embed:""`
	Broadcaster broadcastercmd.ClientCommands `embed:""`
}
