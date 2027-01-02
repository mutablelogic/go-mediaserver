package profile

import (
	"context"
	"log/slog"

	// Packages
	gomedia "github.com/mutablelogic/go-media"
)

///////////////////////////////////////////////////////////////////////////////
// PUBLIC METHODS

// Run the profile manager until cancelled, and publish the changes of the
// server's devices, when it has a broadcaster
func (m *Manager) Run(ctx context.Context, logger *slog.Logger) error {
	if logger == nil {
		logger = slog.New(slog.DiscardHandler)
	}
	if !m.running.CompareAndSwap(false, true) {
		return gomedia.ErrInternalError.With("profile manager is already running")
	}
	defer m.running.Store(false)
	if m.broadcaster != nil {
		m.watchDevices(ctx, logger)
	}
	<-ctx.Done()
	return nil
}

// Running returns true while Run runs, once it's started, and until it
// stops
func (m *Manager) Running() bool {
	return m.running.Load()
}
