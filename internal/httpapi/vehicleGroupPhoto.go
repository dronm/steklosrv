package httpapi

import (
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"strconv"

	"github.com/dronm/steklomarket/internal/models"
	"github.com/dronm/webapp"
)

func vehicleGroupPhotoRoutes(api *webapp.Group) {
	api.GET("/vehicle-groups/{vehicleGroupID}/photos/format",
		webapp.WithName("vehicleGroupPhoto.format"), webapp.WithPermission("vehicleGroup.detail"),
		webapp.WithService("VehicleGroupPhoto", "Format"), webapp.WithBinder(webapp.PathValueBinder[int]("vehicleGroupID")))
	siteCardRoutes(api)
	api.GET(
		"/vehicle-groups/{vehicleGroupID}/site-cards",
		webapp.WithName("vehicleGroup.siteCards"),
		webapp.WithPermission("vehicleGroup.detail"),
		webapp.WithService("VehicleGroupPhoto", "SiteCards"),
		webapp.WithBinder(siteCardScopeBinder()),
	)
	vehicleGroupVehiclePhotoRoutes(api)
	vehicleGroupCommonPhotoRoutes(api)
	api.GET(
		"/vehicle-groups/{vehicleGroupID}/photos",
		webapp.WithName("vehicleGroupPhoto.detail"),
		webapp.WithPermission("vehicleGroup.detail"),
		webapp.WithService("VehicleGroupPhoto", "Detail"),
		webapp.WithBinder(webapp.PathValueBinder[int]("vehicleGroupID")),
	)
	api.PATCH(
		"/vehicle-groups/{vehicleGroupID}/photos/settings",
		webapp.WithName("vehicleGroupPhoto.settings"),
		webapp.WithPermission("vehicleGroup.update"),
		webapp.WithService("VehicleGroupPhoto", "Settings"),
		webapp.WithBinder(vehicleGroupPhotoSettingsBinder()),
	)
	api.POST(
		"/vehicle-groups/{vehicleGroupID}/photos/{slot}/process",
		webapp.WithName("vehicleGroupPhoto.process"),
		webapp.WithPermission("vehicleGroup.update"),
		webapp.WithService("VehicleGroupPhoto", "Process"),
		webapp.WithBinder(vehicleGroupPhotoActionBinder(true)),
	)
	api.DELETE(
		"/vehicle-groups/{vehicleGroupID}/photos/{slot}",
		webapp.WithName("vehicleGroupPhoto.delete"),
		webapp.WithPermission("vehicleGroup.update"),
		webapp.WithService("VehicleGroupPhoto", "Delete"),
		webapp.WithBinder(vehicleGroupPhotoActionBinder(false)),
	)
}

func siteCardScopeBinder() webapp.Binder {
	bind := vehiclePhotoScopeBinder(false)
	return func(r *http.Request) (any, error) {
		if len(r.URL.Query()["glass_kind"]) > 1 {
			return nil, webapp.BadRequest("glass_kind must be supplied at most once", nil)
		}
		return bind(r)
	}
}

func vehicleGroupPhotoSettingsBinder() webapp.Binder {
	return func(r *http.Request) (any, error) {
		id, err := vehicleGroupIDFromRequest(r)
		if err != nil {
			return nil, err
		}
		var body struct {
			Logo *bool `json:"logo"`
		}
		if err := strictPhotoJSON(r.Body, &body); err != nil {
			return nil, fmt.Errorf("decode photo settings: %w", err)
		}
		if body.Logo == nil {
			return nil, webapp.BadRequest("logo setting is required", nil)
		}
		return models.VehicleGroupPhotoSettingsRequest{VehicleGroupID: id, Logo: body.Logo}, nil
	}
}

func vehicleGroupPhotoActionBinder(process bool) webapp.Binder {
	return func(r *http.Request) (any, error) {
		id, err := vehicleGroupIDFromRequest(r)
		if err != nil {
			return nil, err
		}
		input := models.VehicleGroupPhotoActionRequest{
			VehicleGroupID: id,
			Slot:           r.PathValue("slot"),
		}
		if process {
			var body struct {
				BindingID int `json:"binding_id"`
			}
			if err := strictPhotoJSON(r.Body, &body); err != nil && !errors.Is(err, io.EOF) {
				return nil, fmt.Errorf("decode photo process action: %w", err)
			}
			input.BindingID = body.BindingID
		} else if raw := r.URL.Query().Get("binding_id"); raw != "" {
			input.BindingID, err = strconv.Atoi(raw)
			if err != nil || input.BindingID <= 0 {
				return nil, webapp.BadRequest("binding_id must be positive", nil)
			}
		}
		return input, nil
	}
}

func strictPhotoJSON(body io.Reader, output any) error {
	decoder := json.NewDecoder(body)
	decoder.DisallowUnknownFields()
	if err := decoder.Decode(output); err != nil {
		return err
	}
	if err := decoder.Decode(new(any)); !errors.Is(err, io.EOF) {
		return fmt.Errorf("unexpected data after JSON object")
	}
	return nil
}
