package httpapi

import (
	"encoding/json"
	"net/http"
	"strconv"

	"github.com/dronm/steklomarket/internal/models"
	"github.com/dronm/steklomarket/internal/services"
	"github.com/dronm/steklomarket/pkg/photoframe"
	"github.com/dronm/webapp"
)

func equipmentCollageMultipart(r *http.Request, input services.VehicleGroupEditablePhotoInput) (any, error) {
	r.Body = http.MaxBytesReader(nil, r.Body, 100<<20)
	if err := r.ParseMultipartForm(100 << 20); err != nil {
		return nil, webapp.BadRequest("invalid or oversized collage upload", nil)
	}
	if r.MultipartForm != nil {
		defer r.MultipartForm.RemoveAll()
	}
	var err error
	input.GlassKind, err = glassKindFromRequest(r)
	if err != nil {
		return nil, err
	}
	input.OptionSignature, err = photoOptionSignatureFromRequest(r)
	if err != nil {
		return nil, err
	}
	if raw := r.FormValue("logo"); raw != "true" && raw != "false" {
		return nil, webapp.BadRequest("logo must be true or false", nil)
	}
	input.Logo = r.FormValue("logo") == "true"
	var ids []int64
	if err := json.Unmarshal([]byte(r.FormValue("sources")), &ids); err != nil || len(ids) < 1 || len(ids) > 4 {
		return nil, webapp.BadRequest("select one to four collage sources", nil)
	}
	var framings []*photoframe.Framing
	if values, exists := r.MultipartForm.Value["framings"]; exists {
		if len(values) != 1 || len(values[0]) > 4096 {
			return nil, webapp.BadRequest("invalid collage framings", nil)
		}
		var entries []json.RawMessage
		if err := json.Unmarshal([]byte(values[0]), &entries); err != nil || len(entries) != len(ids) {
			return nil, webapp.BadRequest("one framing is required per collage source", nil)
		}
		for _, entry := range entries {
			if string(entry) == "null" {
				framings = append(framings, nil)
				continue
			}
			framing, err := parsePhotoFraming(string(entry))
			if err != nil {
				return nil, err
			}
			framings = append(framings, framing)
		}
	}
	fail := func() {
		for _, component := range input.Components {
			if closer, ok := component.Upload.Reader.(interface{ Close() error }); ok {
				closer.Close()
			}
		}
	}
	for index, id := range ids {
		component := services.EditablePhotoComponent{SourceItemID: id}
		if len(framings) > 0 {
			component.Framing = framings[index]
		}
		file, header, err := r.FormFile("file_" + strconv.Itoa(index))
		if err == nil {
			if id != 0 || header.Size > 24<<20 {
				file.Close()
				fail()
				return nil, webapp.BadRequest("choose one bounded file or AGC photo per source", nil)
			}
			component.Upload = services.MediaAssetUploadFileInput{Reader: file, FileName: header.Filename, ContentType: header.Header.Get("Content-Type"), SizeBytes: header.Size}
		} else if err != http.ErrMissingFile || id <= 0 {
			fail()
			return nil, webapp.BadRequest("collage source is missing", nil)
		}
		input.Components = append(input.Components, component)
	}
	input.Texts = []string{"", "", "", "", ""}
	return input, nil
}

func brandPhotoLookupBinder(r *http.Request) (any, error) {
	var selection models.VehicleGroupBrandPhotoSelection
	var err error
	selection.ProductBrandID, err = strconv.Atoi(r.URL.Query().Get("product_brand_id"))
	if err != nil || selection.ProductBrandID <= 0 {
		return nil, webapp.BadRequest("brand id is required", nil)
	}
	selection.PhotoColor = models.PhotoColor(r.URL.Query().Get("photo_color"))
	if !selection.PhotoColor.IsValid() {
		return nil, webapp.BadRequest("invalid photo color", nil)
	}
	for key, target := range map[string]*bool{"is_acoustic": &selection.IsAcoustic, "has_hud": &selection.HasHUD, "has_full_heat_wire": &selection.HasFullHeatWire} {
		raw := r.URL.Query().Get(key)
		if raw != "true" && raw != "false" {
			return nil, webapp.BadRequest("invalid brand photo option", nil)
		}
		*target = raw == "true"
	}
	return selection, nil
}
