package httpapi

import (
	"encoding/json"
	"io"
	"net/http"
	"strconv"
	"strings"
	"time"

	"github.com/dronm/steklomarket/internal/services"
	"github.com/dronm/webapp"
)

func vehicleGroupSubgroupPhotoRoutes(api *webapp.Group) {
	api.GET("/vehicle-groups/{vehicleGroupID}/photos/subgroups",
		webapp.WithName("vehicleGroupPhoto.subgroups"), webapp.WithPermission("vehicleGroup.detail"),
		webapp.WithService("VehicleGroupPhoto", "Subgroups"), webapp.WithBinder(webapp.PathValueBinder[int]("vehicleGroupID")))
	api.POST("/vehicle-groups/{vehicleGroupID}/photos/subgroups/{variantID}/{slot}/process",
		webapp.WithName("vehicleGroupPhoto.subgroupProcess"), webapp.WithPermission("vehicleGroup.update"),
		webapp.WithTimeout(400*time.Second), webapp.WithService("VehicleGroupPhoto", "SubgroupProcess"), webapp.WithBinder(vehicleGroupSubgroupPhotoBinder(true)))
	api.DELETE("/vehicle-groups/{vehicleGroupID}/photos/subgroups/{variantID}/{slot}",
		webapp.WithName("vehicleGroupPhoto.subgroupDelete"), webapp.WithPermission("vehicleGroup.update"),
		webapp.WithService("VehicleGroupPhoto", "SubgroupDelete"), webapp.WithBinder(vehicleGroupSubgroupPhotoBinder(false)))
}

func vehicleGroupSubgroupPhotoBinder(process bool) webapp.Binder {
	return func(r *http.Request) (any, error) {
		groupID, err := vehicleGroupIDFromRequest(r)
		if err != nil {
			return nil, err
		}
		variantID, err := strconv.Atoi(r.PathValue("variantID"))
		if err != nil || variantID <= 0 {
			return nil, webapp.BadRequest("subgroup id must be positive", nil)
		}
		input := services.VehicleGroupSubgroupPhotoInput{GroupID: groupID, VariantID: variantID, Slot: r.PathValue("slot")}
		if !process {
			return input, nil
		}
		return editablePhotoMultipart(r, input, true)
	}
}

func editablePhotoMultipart(r *http.Request, input services.VehicleGroupSubgroupPhotoInput, requireTexts bool) (any, error) {
	var err error
	// Bound the entire multipart request before parsing, including text fields.
	r.Body = http.MaxBytesReader(nil, r.Body, 26<<20)
	if err := r.ParseMultipartForm(26 << 20); err != nil {
		return nil, webapp.BadRequest("invalid or oversized photo upload", nil)
	}
	if r.MultipartForm != nil {
		defer r.MultipartForm.RemoveAll()
	}
	if requireTexts {
		if err := json.Unmarshal([]byte(r.FormValue("texts")), &input.Texts); err != nil || len(input.Texts) != 5 {
			return nil, webapp.BadRequest("five photo text fields are required", nil)
		}
	} else {
		input.Texts = []string{"", "", "", "", ""}
	}
	if raw := strings.TrimSpace(r.FormValue("logo")); raw != "" {
		switch raw {
		case "true":
			input.Logo = true
		case "false":
			input.Logo = false
		default:
			return nil, webapp.BadRequest("logo must be true or false", nil)
		}
	}
	if raw := r.FormValue("source_item_id"); raw != "" {
		input.SourceItemID, err = strconv.ParseInt(raw, 10, 64)
		if err != nil || input.SourceItemID <= 0 {
			return nil, webapp.BadRequest("AGC source id must be positive", nil)
		}
	}
	file, header, err := r.FormFile("file")
	if err == nil {
		// The parser keeps files in memory within the same bound; the service closes this reader.
		input.Upload = services.MediaAssetUploadFileInput{Reader: file, FileName: header.Filename, ContentType: header.Header.Get("Content-Type"), SizeBytes: header.Size}
	} else if err != http.ErrMissingFile {
		return nil, webapp.BadRequest("invalid photo file", nil)
	}
	if input.SourceItemID > 0 && input.Upload.Reader != nil {
		if closer, ok := input.Upload.Reader.(io.Closer); ok {
			closer.Close()
		}
		return nil, webapp.BadRequest("choose either a file or an AGC photo", nil)
	}
	return input, nil
}
