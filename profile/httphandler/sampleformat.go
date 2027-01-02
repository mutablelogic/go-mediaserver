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

// sampleFormatName is the name of a sample format in the path
type sampleFormatName struct {
	Name string `json:"name" help:"Sample format name" example:"fltp"`
}

///////////////////////////////////////////////////////////////////////////////
// PRIVATE METHODS

func sampleFormatListHandler(manager *profile.Manager, router *httprouter.Router, documentation *openapi.MarkdownDoc) error {
	return router.Register("sampleformat", nil, func(path httprequest.PathItem) {
		path.Tag(tagCapabilities)

		// GET
		path.Get(func(w http.ResponseWriter, r *http.Request) {
			var req schema.SampleFormatListRequest
			if err := httprequest.Query(r.URL.Query(), &req); err != nil {
				_ = httpresponse.Error(w, mediaserver.HTTPErr(err))
			} else if list, err := manager.ListSampleFormats(r.Context(), req); err != nil {
				_ = httpresponse.Error(w, mediaserver.HTTPErr(err))
			} else {
				_ = httpresponse.JSON(w, http.StatusOK, httprequest.Indent(r), list)
			}
		}, func(op httprequest.PathOperation) {
			op.Summary("List Sample Formats")
			op.Description(documentation.Section(3, "GET /sampleformat").Body)
			op.Query(jsonschema.MustFor[schema.SampleFormatListRequest]())
			op.JSONResponse(http.StatusOK, jsonschema.MustFor[schema.SampleFormatList](), "List of sample formats")
			op.ErrorResponse(http.StatusBadRequest, "Invalid request")
		})
	})
}

func sampleFormatGetHandler(manager *profile.Manager, router *httprouter.Router, documentation *openapi.MarkdownDoc) error {
	return router.Register("sampleformat/{name}", jsonschema.MustFor[sampleFormatName](), func(path httprequest.PathItem) {
		path.Tag(tagCapabilities)

		// GET
		path.Get(func(w http.ResponseWriter, r *http.Request) {
			name := r.PathValue("name")
			if format, err := manager.GetSampleFormat(r.Context(), name); err != nil {
				_ = httpresponse.Error(w, mediaserver.HTTPErr(err), name)
			} else {
				_ = httpresponse.JSON(w, http.StatusOK, httprequest.Indent(r), format)
			}
		}, func(op httprequest.PathOperation) {
			op.Summary("Get Sample Format")
			op.Description(documentation.Section(3, "GET /sampleformat/{name}").Body)
			op.JSONResponse(http.StatusOK, jsonschema.MustFor[gomedia.SampleFormat](), "Sample format")
			op.ErrorResponse(http.StatusNotFound, "Sample format not found")
		})
	})
}
