package test

import (
	"context"
	"net/http"
	"net/http/httptest"
	"testing"

	// Packages
	profile "github.com/mutablelogic/go-mediaserver/profile"
	httpclient "github.com/mutablelogic/go-mediaserver/profile/httpclient"
	httphandler "github.com/mutablelogic/go-mediaserver/profile/httphandler"
	httprouter "github.com/mutablelogic/go-server/pkg/httprouter"
)

///////////////////////////////////////////////////////////////////////////////
// GLOBALS

// serverPrefix is the path the handlers are served under
const serverPrefix = "/api"

///////////////////////////////////////////////////////////////////////////////
// LIFECYCLE

// NewProfileServer serves a profile manager over HTTP until the test ends, and
// returns the URL the handlers are under, and the router
func NewProfileServer(t testing.TB, opt ...profile.Opt) (string, *httprouter.Router) {
	t.Helper()
	router, err := httprouter.NewRouter(context.Background(), http.NewServeMux(), serverPrefix, "*", "go-mediaserver", "test")
	if err != nil {
		t.Fatal(err)
	}
	if err := httphandler.RegisterHandlers(NewProfileManager(t, opt...), router); err != nil {
		t.Fatal(err)
	}
	server := httptest.NewServer(router)
	t.Cleanup(server.Close)
	return server.URL + serverPrefix, router
}

// NewProfileClient returns a client of a profile manager, which is served over
// HTTP until the test ends
func NewProfileClient(t testing.TB, opt ...profile.Opt) *httpclient.Client {
	t.Helper()
	url, _ := NewProfileServer(t, opt...)
	client, err := httpclient.New(url)
	if err != nil {
		t.Fatal(err)
	}
	return client
}
