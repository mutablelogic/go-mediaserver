package httphandler_test

import (
	"errors"
	"net/http"
	"net/url"
	"testing"

	// Packages
	client "github.com/mutablelogic/go-client"
	test "github.com/mutablelogic/go-mediaserver/test"
	httpresponse "github.com/mutablelogic/go-server/pkg/httpresponse"
	assert "github.com/stretchr/testify/assert"
)

func Test_Codec_001(t *testing.T) {
	// A query which isn't valid is a bad request
	c := test.NewProfileClient(t)
	for _, query := range []url.Values{{"limit": {"-1"}}, {"type": {"abacus"}}, {"is_encoder": {"perhaps"}}} {
		err := c.DoWithContext(t.Context(), client.MethodGet, nil, client.OptPath("codec"), client.OptQuery(query))
		response, ok := errors.AsType[httpresponse.ErrResponse](err)
		if assert.True(t, ok, "%v: %v", query, err) {
			assert.Equal(t, http.StatusBadRequest, response.Code, query)
		}
	}
}
