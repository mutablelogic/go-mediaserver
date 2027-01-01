package test

import (
	"context"
	"testing"
	"time"

	// Packages
	profile "github.com/mutablelogic/go-mediaserver/profile"
)

///////////////////////////////////////////////////////////////////////////////
// LIFECYCLE

// NewProfileManager returns a profile manager
func NewProfileManager(t testing.TB, opt ...profile.Opt) *profile.Manager {
	t.Helper()
	manager, err := profile.New(opt...)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(RunProfileManager(t, manager))
	return manager
}

// Ensure a profile manager runs, until the function it returns is
// called
func RunProfileManager(t testing.TB, manager *profile.Manager) func() {
	t.Helper()
	ctx, cancel := context.WithCancel(context.Background())
	done := make(chan error)
	go func() { done <- manager.Run(ctx, nil) }()
	for !manager.Running() {
		time.Sleep(time.Millisecond)
	}
	return func() {
		cancel()
		if err := <-done; err != nil {
			t.Error(err)
		}
	}
}
