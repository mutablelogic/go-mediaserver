package httphandler

import (
	"net/http"

	// Packages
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
// PRIVATE METHODS

func hardwareListHandler(manager *profile.Manager, router *httprouter.Router, documentation *openapi.MarkdownDoc) error {
	return router.Register("hardware", nil, func(path httprequest.PathItem) {
		path.Tag(tagCapabilities)

		// GET
		path.Get(func(w http.ResponseWriter, r *http.Request) {
			var req schema.HardwareListRequest
			if err := httprequest.Query(r.URL.Query(), &req); err != nil {
				_ = httpresponse.Error(w, mediaserver.HTTPErr(err))
			} else if list, err := manager.ListHardware(r.Context(), req); err != nil {
				_ = httpresponse.Error(w, mediaserver.HTTPErr(err))
			} else {
				_ = httpresponse.JSON(w, http.StatusOK, httprequest.Indent(r), list)
			}
		}, func(op httprequest.PathOperation) {
			op.Summary("List Hardware")
			op.Description(documentation.Section(3, "GET /hardware").Body)
			op.Query(jsonschema.MustFor[schema.HardwareListRequest]())
			op.JSONResponse(http.StatusOK, jsonschema.MustFor[schema.HardwareList](), "List of hardware")
			op.ErrorResponse(http.StatusBadRequest, "Invalid request")
		})
	})
}
