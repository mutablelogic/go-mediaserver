package mediaserver_test

import (
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"net/http/httptest"
	"testing"

	// Packages
	gomedia "github.com/mutablelogic/go-media"
	mediaserver "github.com/mutablelogic/go-mediaserver"
	httpresponse "github.com/mutablelogic/go-server/pkg/httpresponse"
	sqlite "github.com/mutablelogic/go-sqlite"
	assert "github.com/stretchr/testify/assert"
)

func Test_HTTPErr(t *testing.T) {
	assert.NoError(t, mediaserver.HTTPErr(nil))

	for _, test := range []struct {
		err  error
		code int
	}{
		{gomedia.ErrBadParameter.With("width"), http.StatusBadRequest},
		{gomedia.ErrNotFound.Withf("pixel format %q not found", "abacus"), http.StatusNotFound},
		{gomedia.ErrNotImplemented, http.StatusNotImplemented},
		{gomedia.ErrInternalError.With("no memory"), http.StatusInternalServerError},
		{fmt.Errorf("wrapped: %w", gomedia.ErrNotFound), http.StatusNotFound},
		{errors.New("another"), http.StatusInternalServerError},
		{httpresponse.ErrConflict.With("busy"), http.StatusConflict},
		{sqlite.ErrBadParameter.With("name"), http.StatusBadRequest},
		{sqlite.ErrNotFound, http.StatusNotFound},
		{sqlite.ErrNotImplemented, http.StatusNotImplemented},
		{sqlite.ErrConflict.With("serial"), http.StatusConflict},
		{sqlite.ErrNotAvailable, http.StatusServiceUnavailable},
		{sqlite.NewDatabaseError(errors.New("unique"), sqlite.ErrUniqueViolation, sqlite.ErrConflict), http.StatusConflict},
		{sqlite.NewDatabaseError(errors.New("disk")), http.StatusInternalServerError},
	} {
		t.Run(test.err.Error(), func(t *testing.T) {
			err := mediaserver.HTTPErr(test.err)
			assert.ErrorIs(t, err, test.err)
			assert.Equal(t, test.err.Error(), err.Error())

			// As a handler writes it
			w := httptest.NewRecorder()
			assert.NoError(t, httpresponse.Error(w, err))
			assert.Equal(t, test.code, w.Code)
			var response httpresponse.ErrResponse
			assert.NoError(t, json.Unmarshal(w.Body.Bytes(), &response))
			assert.Equal(t, test.code, response.Code)
			assert.Equal(t, test.err.Error(), response.Reason)
		})
	}
}
