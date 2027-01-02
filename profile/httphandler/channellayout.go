package httphandler

import (
	"net/http"

	// Packages
	gomedia "github.com/mutablelogic/go-media"
	mediaserver "github.com/mutablelogic/go-mediaserver"
	profile "github.com/mutablelogic/go-mediaserver/profile"
	schema "github.com/mutablelogic/go-mediaserver/profile/schema"
	httprequest "github.com/mutablelogic/go-server/pkg/httprequest"
	httpresponse "github.com/mutablelogic/go-server/pkg/httpresponse"
	httprouter "github.com/mutablelogic/go-server/pkg/httprouter"
	jsonschema "github.com/mutablelogic/go-server/pkg/jsonschema"
	openapi "github.com/mutablelogic/go-server/pkg/openapi"
)

///////////////////////////////////////////////////////////////////////////////
// TYPES

// channelLayoutName is the name of a channel layout in the path
type channelLayoutName struct {
	Name string `json:"name" help:"Channel layout name" example:"5.1"`
}

///////////////////////////////////////////////////////////////////////////////
// PRIVATE METHODS

func channelLayoutListHandler(manager *profile.Manager, router *httprouter.Router, documentation *openapi.MarkdownDoc) error {
	return router.Register("channellayout", nil, func(path httprequest.PathItem) {
		path.Tag(tagCapabilities)

		// GET
		path.Get(func(w http.ResponseWriter, r *http.Request) {
			var req schema.ChannelLayoutListRequest
			if err := httprequest.Query(r.URL.Query(), &req); err != nil {
				_ = httpresponse.Error(w, mediaserver.HTTPErr(err))
			} else if list, err := manager.ListChannelLayouts(r.Context(), req); err != nil {
				_ = httpresponse.Error(w, mediaserver.HTTPErr(err))
			} else {
				_ = httpresponse.JSON(w, http.StatusOK, httprequest.Indent(r), list)
			}
		}, func(op httprequest.PathOperation) {
			op.Summary("List Channel Layouts")
			op.Description(documentation.Section(3, "GET /channellayout").Body)
			op.Query(jsonschema.MustFor[schema.ChannelLayoutListRequest]())
			op.JSONResponse(http.StatusOK, jsonschema.MustFor[schema.ChannelLayoutList](), "List of channel layouts")
			op.ErrorResponse(http.StatusBadRequest, "Invalid request")
		})
	})
}

func channelLayoutGetHandler(manager *profile.Manager, router *httprouter.Router, documentation *openapi.MarkdownDoc) error {
	return router.Register("channellayout/{name}", jsonschema.MustFor[channelLayoutName](), func(path httprequest.PathItem) {
		path.Tag(tagCapabilities)

		// GET
		path.Get(func(w http.ResponseWriter, r *http.Request) {
			name := r.PathValue("name")
			if layout, err := manager.GetChannelLayout(r.Context(), name); err != nil {
				_ = httpresponse.Error(w, mediaserver.HTTPErr(err), name)
			} else {
				_ = httpresponse.JSON(w, http.StatusOK, httprequest.Indent(r), layout)
			}
		}, func(op httprequest.PathOperation) {
			op.Summary("Get Channel Layout")
			op.Description(documentation.Section(3, "GET /channellayout/{name}").Body)
			op.JSONResponse(http.StatusOK, jsonschema.MustFor[gomedia.ChannelLayout](), "Channel layout")
			op.ErrorResponse(http.StatusNotFound, "Channel layout not found")
		})
	})
}
