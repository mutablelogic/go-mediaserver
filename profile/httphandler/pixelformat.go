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

// pixelFormatName is the name of a pixel format in the path
type pixelFormatName struct {
	Name string `json:"name" help:"Pixel format name" example:"yuv420p"`
}

///////////////////////////////////////////////////////////////////////////////
// PRIVATE METHODS

func pixelFormatListHandler(manager *profile.Manager, router *httprouter.Router, documentation *openapi.MarkdownDoc) error {
	return router.Register("pixelformat", nil, func(path httprequest.PathItem) {
		path.Tag(tagCapabilities)

		// GET
		path.Get(func(w http.ResponseWriter, r *http.Request) {
			var req schema.PixelFormatListRequest
			if err := httprequest.Query(r.URL.Query(), &req); err != nil {
				_ = httpresponse.Error(w, mediaserver.HTTPErr(err))
			} else if list, err := manager.ListPixelFormats(r.Context(), req); err != nil {
				_ = httpresponse.Error(w, mediaserver.HTTPErr(err))
			} else {
				_ = httpresponse.JSON(w, http.StatusOK, httprequest.Indent(r), list)
			}
		}, func(op httprequest.PathOperation) {
			op.Summary("List Pixel Formats")
			op.Description(documentation.Section(3, "GET /pixelformat").Body)
			op.Query(jsonschema.MustFor[schema.PixelFormatListRequest]())
			op.JSONResponse(http.StatusOK, jsonschema.MustFor[schema.PixelFormatList](), "List of pixel formats")
			op.ErrorResponse(http.StatusBadRequest, "Invalid request")
		})
	})
}

func pixelFormatGetHandler(manager *profile.Manager, router *httprouter.Router, documentation *openapi.MarkdownDoc) error {
	return router.Register("pixelformat/{name}", jsonschema.MustFor[pixelFormatName](), func(path httprequest.PathItem) {
		path.Tag(tagCapabilities)

		// GET
		path.Get(func(w http.ResponseWriter, r *http.Request) {
			name := r.PathValue("name")
			if format, err := manager.GetPixelFormat(r.Context(), name); err != nil {
				_ = httpresponse.Error(w, mediaserver.HTTPErr(err), name)
			} else {
				_ = httpresponse.JSON(w, http.StatusOK, httprequest.Indent(r), format)
			}
		}, func(op httprequest.PathOperation) {
			op.Summary("Get Pixel Format")
			op.Description(documentation.Section(3, "GET /pixelformat/{name}").Body)
			op.JSONResponse(http.StatusOK, jsonschema.MustFor[gomedia.PixelFormat](), "Pixel format")
			op.ErrorResponse(http.StatusNotFound, "Pixel format not found")
		})
	})
}
