package profile

import (
	"context"
	"log/slog"

	// Packages
	gomedia "github.com/mutablelogic/go-media"
)

///////////////////////////////////////////////////////////////////////////////
// PUBLIC METHODS

// Run the profile manager until cancelled
func (m *Manager) Run(ctx context.Context, logger *slog.Logger) error {
	if logger == nil {
		logger = slog.New(slog.DiscardHandler)
	}
	if !m.running.CompareAndSwap(false, true) {
		return gomedia.ErrInternalError.With("profile manager is already running")
	}
	defer m.running.Store(false)
	<-ctx.Done()
	return nil
}

// Running returns true while Run runs, once it's started, and until it
// stops
func (m *Manager) Running() bool {
	return m.running.Load()
}
