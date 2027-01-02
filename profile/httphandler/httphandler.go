// Package httphandler serves the profile manager over HTTP
package httphandler

import (
	_ "embed"
	"errors"

	// Packages
	gomedia "github.com/mutablelogic/go-media"
	profile "github.com/mutablelogic/go-mediaserver/profile"
	httprouter "github.com/mutablelogic/go-server/pkg/httprouter"
	openapi "github.com/mutablelogic/go-server/pkg/openapi"
)

///////////////////////////////////////////////////////////////////////////////
// GLOBALS

//go:embed README.md
var readme []byte

// The tags group the operations in the documentation
const (
	tagProfile      = "Profile"
	tagCapabilities = "Capabilities"
)

///////////////////////////////////////////////////////////////////////////////
// LIFECYCLE

// RegisterHandlers registers the HTTP handlers for the profile manager with
// the router
func RegisterHandlers(manager *profile.Manager, router *httprouter.Router) error {
	if manager == nil || router == nil {
		return gomedia.ErrBadParameter.With("no manager or router")
	}
	documentation := openapi.ParseMarkdown(readme)
	router.Spec().AddTag(tagProfile, documentation.Section(2, tagProfile).Body)
	router.Spec().AddTag(tagCapabilities, documentation.Section(2, tagCapabilities).Body)
	router.Spec().AddTagGroup("Profiles", tagProfile, tagCapabilities)
	return errors.Join(
		profileListHandler(manager, router, documentation),
		profileHandler(manager, router, documentation),
		pixelFormatListHandler(manager, router, documentation),
		pixelFormatGetHandler(manager, router, documentation),
		sampleFormatListHandler(manager, router, documentation),
		sampleFormatGetHandler(manager, router, documentation),
		channelLayoutListHandler(manager, router, documentation),
		channelLayoutGetHandler(manager, router, documentation),
		codecListHandler(manager, router, documentation),
		formatListHandler(manager, router, documentation),
		deviceListHandler(manager, router, documentation),
		hardwareListHandler(manager, router, documentation),
	)
}
