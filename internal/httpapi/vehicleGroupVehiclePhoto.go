package httpapi

import (
	"encoding/hex"
	"encoding/json"
	"io"
	"net/http"
	"strconv"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/dronm/steklomarket/internal/models"
	"github.com/dronm/steklomarket/internal/services"
	"github.com/dronm/steklomarket/pkg/photoframe"
	"github.com/dronm/webapp"
)

func vehicleGroupVehiclePhotoRoutes(api *webapp.Group) {
	api.GET("/vehicle-groups/{vehicleGroupID}/photos/vehicles",
		webapp.WithName("vehicleGroupPhoto.vehicles"), webapp.WithPermission("vehicleGroup.detail"),
		webapp.WithService("VehicleGroupPhoto", "VehiclePhotos"), webapp.WithBinder(vehiclePhotoScopeBinder(false)))
	api.POST("/vehicle-groups/{vehicleGroupID}/photos/vehicles/settings",
		webapp.WithName("vehicleGroupPhoto.vehicleSettings"), webapp.WithPermission("vehicleGroup.update"),
		webapp.WithService("VehicleGroupPhoto", "VehicleSettings"), webapp.WithBinder(vehiclePhotoScopeBinder(true)))
	api.POST("/vehicle-groups/{vehicleGroupID}/photos/vehicles/recalculate",
		webapp.WithName("vehicleGroupPhoto.vehicleRecalculate"), webapp.WithPermission("vehicleGroup.update"),
		webapp.WithService("VehicleGroupPhoto", "VehicleRecalculate"), webapp.WithBinder(vehiclePhotoScopeBinder(true)))
	api.POST("/vehicle-groups/{vehicleGroupID}/photos/vehicles/{vehicleID}/{slot}/reuse",
		webapp.WithName("vehicleGroupPhoto.vehicleReuse"), webapp.WithPermission("vehicleGroup.update"),
		webapp.WithService("VehicleGroupPhoto", "VehicleReuse"), webapp.WithBinder(vehiclePhotoReuseBinder()))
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
			input.GlassKind, err = glassKindFromRequest(r)
			if err != nil {
				return nil, err
			}
			return input, nil
		}
		return editablePhotoMultipart(r, input, true)
	}
}

func vehiclePhotoScopeBinder(write bool) webapp.Binder {
	return func(r *http.Request) (any, error) {
		groupID, err := vehicleGroupIDFromRequest(r)
		if err != nil {
			return nil, err
		}
		kind := r.URL.Query().Get("glass_kind")
		if write {
			var body struct {
				GlassKind string `json:"glass_kind"`
			}
			if err := strictPhotoJSON(r.Body, &body); err != nil {
				return nil, webapp.BadRequest("invalid photo glass-kind settings", nil)
			}
			if kind != "" && kind != body.GlassKind {
				return nil, webapp.BadRequest("conflicting glass_kind values", nil)
			}
			kind = body.GlassKind
		}
		if write || kind != "" {
			if err := services.ValidatePhotoGlassKind(kind); err != nil {
				return nil, err
			}
		}
		return services.VehicleGroupPhotoScopeInput{GroupID: groupID, GlassKind: kind}, nil
	}
}

func glassKindFromRequest(r *http.Request) (string, error) {
	kind := r.URL.Query().Get("glass_kind")
	formKind := r.PostForm.Get("glass_kind")
	if r.MultipartForm != nil {
		if values := r.MultipartForm.Value["glass_kind"]; len(values) > 0 {
			formKind = values[0]
		}
	}
	if formKind != "" {
		if kind != "" && kind != formKind {
			return "", webapp.BadRequest("conflicting glass_kind values", nil)
		}
		kind = formKind
	}
	if err := services.ValidatePhotoGlassKind(kind); err != nil {
		return "", err
	}
	return kind, nil
}

func vehiclePhotoReuseBinder() webapp.Binder {
	return func(r *http.Request) (any, error) {
		groupID, err := vehicleGroupIDFromRequest(r)
		if err != nil {
			return nil, err
		}
		vehicleID, err := strconv.Atoi(r.PathValue("vehicleID"))
		if err != nil || vehicleID <= 0 {
			return nil, webapp.BadRequest("vehicle id must be positive", nil)
		}
		var body struct {
			GlassKind       string `json:"glass_kind"`
			SourceVehicleID int    `json:"source_vehicle_id"`
		}
		if err := strictPhotoJSON(r.Body, &body); err != nil {
			return nil, webapp.BadRequest("invalid archived photo selection", nil)
		}
		if err := services.ValidatePhotoGlassKind(body.GlassKind); err != nil {
			return nil, err
		}
		if body.SourceVehicleID <= 0 {
			return nil, webapp.BadRequest("source_vehicle_id must be positive", nil)
		}
		if kind := r.URL.Query().Get("glass_kind"); kind != "" && kind != body.GlassKind {
			return nil, webapp.BadRequest("conflicting glass_kind values", nil)
		}
		return services.VehicleGroupPhotoReuseInput{GroupID: groupID, GlassKind: body.GlassKind, VehicleID: vehicleID, SourceVehicleID: body.SourceVehicleID, Slot: r.PathValue("slot")}, nil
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
	input.GlassKind, err = glassKindFromRequest(r)
	if err != nil {
		return nil, err
	}
	if values, exists := r.MultipartForm.Value["framing"]; exists {
		if len(values) != 1 {
			return nil, webapp.BadRequest("framing must be supplied once", nil)
		}
		input.Framing, err = parsePhotoFraming(values[0])
		if err != nil {
			return nil, err
		}
	}
	input.VehicleSignature = strings.TrimSpace(r.FormValue("vehicle_signature"))
	if input.VehicleSignature != "" {
		decoded, err := hex.DecodeString(input.VehicleSignature)
		if err != nil || len(decoded) != 32 {
			return nil, webapp.BadRequest("invalid vehicle signature", nil)
		}
		input.VehicleSignature = strings.ToLower(input.VehicleSignature)
	}
	input.OptionSignature, err = photoOptionSignatureFromRequest(r)
	if err != nil {
		return nil, err
	}
	if requireTexts && input.Slot != "customer" {
		if err := json.Unmarshal([]byte(r.FormValue("texts")), &input.Texts); err != nil {
			return nil, webapp.BadRequest("invalid photo text fields", nil)
		}
		if input.Slot == "catalog" {
			if len(input.Texts) != 3 && len(input.Texts) != 5 {
				return nil, webapp.BadRequest("catalog photo requires three text fields or five legacy fields", nil)
			}
		} else if len(input.Texts) != 5 {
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
	if values, provided := r.MultipartForm.Value["labels"]; provided {
		if len(values) != 1 {
			return nil, webapp.BadRequest("invalid photo labels", nil)
		}
		var labels []json.RawMessage
		if err := json.Unmarshal([]byte(values[0]), &labels); err != nil || labels == nil || len(labels) > 40 {
			return nil, webapp.BadRequest("invalid photo labels", nil)
		}
		input.Labels = make([]string, len(labels))
		for index, raw := range labels {
			if strings.TrimSpace(string(raw)) == "null" {
				return nil, webapp.BadRequest("photo labels must be strings", nil)
			}
			if err := json.Unmarshal(raw, &input.Labels[index]); err != nil || utf8.RuneCountInString(input.Labels[index]) > 4000 {
				return nil, webapp.BadRequest("invalid photo label", nil)
			}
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

func parsePhotoFraming(raw string) (*photoframe.Framing, error) {
	if len(raw) > 1024 || strings.TrimSpace(raw) == "null" {
		return nil, webapp.BadRequest("invalid photo framing", nil)
	}
	var framing photoframe.Framing
	if err := strictPhotoJSON(strings.NewReader(raw), &framing); err != nil {
		return nil, webapp.BadRequest("invalid photo framing", nil)
	}
	if err := services.ValidatePhotoFraming(framing); err != nil {
		return nil, err
	}
	return &framing, nil
}
