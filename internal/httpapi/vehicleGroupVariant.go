package httpapi

import (
	"encoding/json"
	"fmt"
	"net/http"

	"github.com/dronm/steklomarket/internal/models"
	"github.com/dronm/webapp"
)

func vehicleGroupVariantRoutes(api *webapp.Group) {
	api.POST(
		"/vehicle-group-variants",
		webapp.WithName("vehicleGroupVariant.create"),
		webapp.WithPermission("vehicleGroupVariant.create"),
		webapp.WithService("VehicleGroupVariant", "Create"),
		webapp.WithBinder(webapp.InsertInputBinder[*models.VehicleGroupVariant]()),
		webapp.WithSuccessCode(http.StatusCreated),
	)

	api.POST(
		"/vehicle-group-variants/merge",
		webapp.WithName("vehicleGroupVariant.merge"),
		webapp.WithPermission("vehicleGroupVariant.merge"),
		webapp.WithService("VehicleGroupVariant", "Merge"),
		webapp.WithBinder(vehicleGroupVariantMergeBinder()),
	)

	api.GET(
		"/vehicle-group-variants",
		webapp.WithName("vehicleGroupVariant.list"),
		webapp.WithPermission("vehicleGroupVariant.list"),
		webapp.WithService("VehicleGroupVariant", "List"),
		webapp.WithBinder(webapp.CollectionParamsBinder()),
	)

	api.GET(
		"/vehicle-group-variants/{id}",
		webapp.WithName("vehicleGroupVariant.detail"),
		webapp.WithPermission("vehicleGroupVariant.detail"),
		webapp.WithService("VehicleGroupVariant", "Detail"),
		webapp.WithBinder(webapp.PathValueBinder[int]("id")),
	)

	api.PATCH(
		"/vehicle-group-variants/{id}",
		webapp.WithName("vehicleGroupVariant.update"),
		webapp.WithPermission("vehicleGroupVariant.update"),
		webapp.WithService("VehicleGroupVariant", "Update"),
		webapp.WithBinder(webapp.UpdateByPathKeysBinder[*models.VehicleGroupVariantKey, *models.VehicleGroupVariant]("id")),
	)

	api.DELETE(
		"/vehicle-group-variants/{id}",
		webapp.WithName("vehicleGroupVariant.delete"),
		webapp.WithPermission("vehicleGroupVariant.delete"),
		webapp.WithService("VehicleGroupVariant", "Delete"),
		webapp.WithBinder(webapp.PathValueBinder[int]("id")),
	)
}

func vehicleGroupVariantMergeBinder() webapp.Binder {
	return func(r *http.Request) (any, error) {
		var input models.VehicleGroupVariantMergeInput
		if err := json.NewDecoder(r.Body).Decode(&input); err != nil {
			return nil, fmt.Errorf("decode vehicle group variant merge request: %w", err)
		}

		return input, nil
	}
}
