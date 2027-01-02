package test

import (
	"context"
	"testing"
	"time"

	// Packages
	profile "github.com/mutablelogic/go-mediaserver/profile"
	sqlite "github.com/mutablelogic/go-mediaserver/profile/store/sqlite"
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

// NewProfileStore returns an empty store of saved profiles, in memory, until the test
// ends
func NewProfileStore(t testing.TB) *sqlite.Store {
	t.Helper()
	store, err := sqlite.New(context.Background(), sqlite.Memory)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() {
		if err := store.Close(); err != nil {
			t.Error(err)
		}
	})
	return store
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
