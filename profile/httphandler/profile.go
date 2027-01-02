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

// profileName is the name of a saved profile in the path
type profileName struct {
	Name string `json:"name" help:"Profile name" example:"web-720p"`
}

///////////////////////////////////////////////////////////////////////////////
// PRIVATE METHODS

func profileListHandler(manager *profile.Manager, router *httprouter.Router, documentation *openapi.MarkdownDoc) error {
	return router.Register("profile", nil, func(path httprequest.PathItem) {
		path.Tag(tagProfile)

		// GET
		path.Get(func(w http.ResponseWriter, r *http.Request) {
			var req schema.ProfileListRequest
			if err := httprequest.Query(r.URL.Query(), &req); err != nil {
				_ = httpresponse.Error(w, mediaserver.HTTPErr(err))
			} else if list, err := manager.ListProfiles(r.Context(), req); err != nil {
				_ = httpresponse.Error(w, mediaserver.HTTPErr(err))
			} else {
				_ = httpresponse.JSON(w, http.StatusOK, httprequest.Indent(r), list)
			}
		}, func(op httprequest.PathOperation) {
			op.Summary("List Profiles")
			op.Description(documentation.Section(3, "GET /profile").Body)
			op.Query(jsonschema.MustFor[schema.ProfileListRequest]())
			op.JSONResponse(http.StatusOK, jsonschema.MustFor[schema.ProfileList](), "List of profiles")
			op.ErrorResponse(http.StatusBadRequest, "Invalid request")
		})

		// POST
		path.Post(func(w http.ResponseWriter, r *http.Request) {
			var req schema.ProfileCreateRequest
			if err := httprequest.Read(r, &req); err != nil {
				_ = httpresponse.Error(w, mediaserver.HTTPErr(err))
			} else if result, err := manager.CreateProfile(r.Context(), req.Name, req.ProfileMeta); err != nil {
				_ = httpresponse.Error(w, mediaserver.HTTPErr(err), req.Name)
			} else {
				_ = httpresponse.JSON(w, http.StatusCreated, httprequest.Indent(r), result)
			}
		}, func(op httprequest.PathOperation) {
			op.Summary("Create Profile")
			op.Description(documentation.Section(3, "POST /profile").Body)
			op.RequestBody(jsonschema.MustFor[schema.ProfileCreateRequest]())
			op.JSONResponse(http.StatusCreated, jsonschema.MustFor[schema.Profile](), "Profile")
			op.ErrorResponse(http.StatusBadRequest, "Invalid name or settings")
			op.ErrorResponse(http.StatusConflict, "Profile exists")
		})
	})
}

func profileHandler(manager *profile.Manager, router *httprouter.Router, documentation *openapi.MarkdownDoc) error {
	return router.Register("profile/{name}", jsonschema.MustFor[profileName](), func(path httprequest.PathItem) {
		path.Tag(tagProfile)

		// GET
		path.Get(func(w http.ResponseWriter, r *http.Request) {
			name := r.PathValue("name")
			if result, err := manager.GetProfile(r.Context(), name); err != nil {
				_ = httpresponse.Error(w, mediaserver.HTTPErr(err), name)
			} else {
				_ = httpresponse.JSON(w, http.StatusOK, httprequest.Indent(r), result)
			}
		}, func(op httprequest.PathOperation) {
			op.Summary("Get Profile")
			op.Description(documentation.Section(3, "GET /profile/{name}").Body)
			op.JSONResponse(http.StatusOK, jsonschema.MustFor[schema.Profile](), "Profile")
			op.ErrorResponse(http.StatusNotFound, "Profile not found")
		})

		// PUT
		path.Put(func(w http.ResponseWriter, r *http.Request) {
			var meta schema.ProfileMeta
			name := r.PathValue("name")
			if serial, err := querySerial(r); err != nil {
				_ = httpresponse.Error(w, mediaserver.HTTPErr(err), name)
			} else if err := httprequest.Read(r, &meta); err != nil {
				_ = httpresponse.Error(w, mediaserver.HTTPErr(err), name)
			} else if result, err := manager.UpdateProfile(r.Context(), name, serial, meta); err != nil {
				_ = httpresponse.Error(w, mediaserver.HTTPErr(err), name)
			} else {
				_ = httpresponse.JSON(w, http.StatusOK, httprequest.Indent(r), result)
			}
		}, func(op httprequest.PathOperation) {
			op.Summary("Update Profile")
			op.Description(documentation.Section(3, "PUT /profile/{name}").Body)
			op.Query(jsonschema.MustFor[schema.ProfileSerialRequest]())
			op.RequestBody(jsonschema.MustFor[schema.ProfileMeta]())
			op.JSONResponse(http.StatusOK, jsonschema.MustFor[schema.Profile](), "Profile")
			op.ErrorResponse(http.StatusBadRequest, "Invalid serial or settings")
			op.ErrorResponse(http.StatusNotFound, "Profile not found")
			op.ErrorResponse(http.StatusConflict, "Profile was updated since it was read")
		})

		// DELETE
		path.Delete(func(w http.ResponseWriter, r *http.Request) {
			name := r.PathValue("name")
			if serial, err := querySerial(r); err != nil {
				_ = httpresponse.Error(w, mediaserver.HTTPErr(err), name)
			} else if result, err := manager.DeleteProfile(r.Context(), name, serial); err != nil {
				_ = httpresponse.Error(w, mediaserver.HTTPErr(err), name)
			} else {
				_ = httpresponse.JSON(w, http.StatusOK, httprequest.Indent(r), result)
			}
		}, func(op httprequest.PathOperation) {
			op.Summary("Delete Profile")
			op.Description(documentation.Section(3, "DELETE /profile/{name}").Body)
			op.Query(jsonschema.MustFor[schema.ProfileSerialRequest]())
			op.JSONResponse(http.StatusOK, jsonschema.MustFor[schema.Profile](), "Profile, as it was")
			op.ErrorResponse(http.StatusBadRequest, "Invalid serial")
			op.ErrorResponse(http.StatusNotFound, "Profile not found")
			op.ErrorResponse(http.StatusConflict, "Profile was updated since it was read")
		})
	})
}

// querySerial returns the serial in the query, which is never zero
func querySerial(r *http.Request) (uint64, error) {
	var req schema.ProfileSerialRequest
	if err := httprequest.Query(r.URL.Query(), &req); err != nil {
		return 0, err
	} else if req.Serial == 0 {
		return 0, gomedia.ErrBadParameter.With("missing serial")
	}
	return req.Serial, nil
}
