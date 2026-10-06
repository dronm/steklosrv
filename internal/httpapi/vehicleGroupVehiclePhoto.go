package httpapi

import (
	"encoding/hex"
	"encoding/json"
	"io"
	"net/http"
	"strconv"
	"strings"
	"time"

	"github.com/dronm/steklomarket/internal/models"
	"github.com/dronm/steklomarket/internal/services"
	"github.com/dronm/webapp"
)

func vehicleGroupVehiclePhotoRoutes(api *webapp.Group) {
	api.GET("/vehicle-groups/{vehicleGroupID}/photos/vehicles",
		webapp.WithName("vehicleGroupPhoto.vehicles"), webapp.WithPermission("vehicleGroup.detail"),
		webapp.WithService("VehicleGroupPhoto", "VehiclePhotos"), webapp.WithBinder(webapp.PathValueBinder[int]("vehicleGroupID")))
	api.POST("/vehicle-groups/{vehicleGroupID}/photos/vehicles/{vehicleID}/{slot}/process",
		webapp.WithName("vehicleGroupPhoto.vehicleProcess"), webapp.WithPermission("vehicleGroup.update"),
		webapp.WithTimeout(400*time.Second), webapp.WithService("VehicleGroupPhoto", "VehicleProcess"), webapp.WithBinder(vehicleGroupVehiclePhotoBinder(true)))
	api.DELETE("/vehicle-groups/{vehicleGroupID}/photos/vehicles/{vehicleID}/{slot}",
		webapp.WithName("vehicleGroupPhoto.vehicleDelete"), webapp.WithPermission("vehicleGroup.update"),
		webapp.WithService("VehicleGroupPhoto", "VehicleDelete"), webapp.WithBinder(vehicleGroupVehiclePhotoBinder(false)))
}

func vehicleGroupVehiclePhotoBinder(process bool) webapp.Binder {
	return func(r *http.Request) (any, error) {
		groupID, err := vehicleGroupIDFromRequest(r)
		if err != nil {
			return nil, err
		}
		vehicleID, err := strconv.Atoi(r.PathValue("vehicleID"))
		if err != nil || vehicleID <= 0 {
			return nil, webapp.BadRequest("vehicle id must be positive", nil)
		}
		input := services.VehicleGroupEditablePhotoInput{GroupID: groupID, VehicleID: vehicleID, Slot: r.PathValue("slot")}
		if !process {
			return input, nil
		}
		return editablePhotoMultipart(r, input, true)
	}
}

func editablePhotoMultipart(r *http.Request, input services.VehicleGroupEditablePhotoInput, requireTexts bool) (any, error) {
	var err error
	// Bound the entire multipart request before parsing, including text fields.
	r.Body = http.MaxBytesReader(nil, r.Body, 26<<20)
	if err := r.ParseMultipartForm(26 << 20); err != nil {
		return nil, webapp.BadRequest("invalid or oversized photo upload", nil)
	}
	if r.MultipartForm != nil {
		defer r.MultipartForm.RemoveAll()
	}
	input.OptionSignature, err = photoOptionSignatureFromRequest(r)
	if err != nil {
		return nil, err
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
	if raw := r.FormValue("labels"); raw != "" {
		if err := json.Unmarshal([]byte(raw), &input.Labels); err != nil || len(input.Labels) > 6 {
			return nil, webapp.BadRequest("invalid equipment labels", nil)
		}
	}
	if raw := r.FormValue("brand_selection"); raw != "" {
		var selection models.VehicleGroupBrandPhotoSelection
		if err := json.Unmarshal([]byte(raw), &selection); err != nil {
			return nil, webapp.BadRequest("invalid brand selection", nil)
		}
		input.BrandSelection = &selection
	}
	if raw := r.FormValue("brand_photo_id"); raw != "" {
		input.BrandPhotoID, err = strconv.Atoi(raw)
		if err != nil || input.BrandPhotoID <= 0 {
			return nil, webapp.BadRequest("invalid brand photo id", nil)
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

func photoOptionSignatureFromRequest(r *http.Request) (string, error) {
	signature := strings.TrimSpace(r.FormValue("option_signature"))
	if signature == "" {
		return "", nil
	}
	decoded, err := hex.DecodeString(signature)
	if err != nil || len(decoded) != 32 {
		return "", webapp.BadRequest("invalid photo option signature", nil)
	}
	return strings.ToLower(signature), nil
}
