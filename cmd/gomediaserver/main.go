package main

import (
	"errors"
	"fmt"
	"os"

	// Packages
	runloop "github.com/mutablelogic/go-media/runloop"
	cmd "github.com/mutablelogic/go-server/pkg/cmd"
	httpresponse "github.com/mutablelogic/go-server/pkg/httpresponse"
	version "github.com/mutablelogic/go-server/pkg/version"
)

///////////////////////////////////////////////////////////////////////////////
// LIFECYCLE

func main() {
	// On macOS, the devices which are plugged in, and removed, are only seen while
	// the main thread handles events
	if err := runloop.Run(func() error {
		return cmd.Main(CLI{}, "gomediaserver is a server for media processing, and its client", version.Version())
	}); err != nil {
		// An error of the server is its reason, rather than its JSON
		if response, ok := errors.AsType[httpresponse.ErrResponse](err); ok && response.Reason != "" {
			err = errors.New(response.Reason)
		}
		fmt.Fprintln(os.Stderr, "Error:", err)
		os.Exit(1)
	}
}
