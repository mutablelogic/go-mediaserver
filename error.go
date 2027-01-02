// Package mediaserver serves go-media over HTTP
package mediaserver

import (
	"errors"

	// Packages
	gomedia "github.com/mutablelogic/go-media"
	httpresponse "github.com/mutablelogic/go-server/pkg/httpresponse"
	sqlite "github.com/mutablelogic/go-sqlite"
)

///////////////////////////////////////////////////////////////////////////////
// PUBLIC METHODS

// HTTPErr returns an error with the HTTP status for it, for httpresponse.Error,
// which still wraps the original. One which has a status already is returned as
// it is, and one which isn't go-media's or go-sqlite's is an internal error. Returns
// nil when err is nil.
func HTTPErr(err error) error {
	if err == nil {
		return nil
	}
	if _, ok := errors.AsType[httpresponse.Err](err); ok {
		return err
	}
	switch {
	case errors.Is(err, gomedia.ErrBadParameter), errors.Is(err, sqlite.ErrBadParameter):
		return httpError{httpresponse.ErrBadRequest, err}
	case errors.Is(err, gomedia.ErrNotFound), errors.Is(err, sqlite.ErrNotFound):
		return httpError{httpresponse.ErrNotFound, err}
	case errors.Is(err, gomedia.ErrNotImplemented), errors.Is(err, sqlite.ErrNotImplemented):
		return httpError{httpresponse.ErrNotImplemented, err}
	case errors.Is(err, sqlite.ErrConflict):
		return httpError{httpresponse.ErrConflict, err}
	case errors.Is(err, sqlite.ErrNotAvailable):
		return httpError{httpresponse.ErrServiceUnavailable, err}
	default:
		return httpError{httpresponse.ErrInternalError, err}
	}
}

///////////////////////////////////////////////////////////////////////////////
// PRIVATE TYPES

// httpError is an error with a status, which isn't in its message
type httpError struct {
	code httpresponse.Err
	err  error
}

func (e httpError) Error() string   { return e.err.Error() }
func (e httpError) Unwrap() []error { return []error{e.code, e.err} }
