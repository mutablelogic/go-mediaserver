// Package mediaserver serves go-media over HTTP
package mediaserver

import (
	"errors"

	// Packages
	gomedia "github.com/mutablelogic/go-media"
	httpresponse "github.com/mutablelogic/go-server/pkg/httpresponse"
)

///////////////////////////////////////////////////////////////////////////////
// PUBLIC METHODS

// HTTPErr returns an error with the HTTP status for it, for httpresponse.Error,
// which still wraps the original. One which has a status already is returned as
// it is, and one which isn't go-media's is an internal error. Returns nil when
// err is nil.
func HTTPErr(err error) error {
	if err == nil {
		return nil
	}
	if _, ok := errors.AsType[httpresponse.Err](err); ok {
		return err
	}
	switch {
	case errors.Is(err, gomedia.ErrBadParameter):
		return httpError{httpresponse.ErrBadRequest, err}
	case errors.Is(err, gomedia.ErrNotFound):
		return httpError{httpresponse.ErrNotFound, err}
	case errors.Is(err, gomedia.ErrNotImplemented):
		return httpError{httpresponse.ErrNotImplemented, err}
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
