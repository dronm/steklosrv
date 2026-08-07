package httpapi

import (
	"encoding/json"
	"fmt"
	"net/http"

	"github.com/dronm/steklomarket/internal/models"
	"github.com/dronm/webapp"
)

func vehicleGroupRoutes(api *webapp.Group) {
	api.POST(
		"/vehicle-groups",
		webapp.WithName("vehicleGroup.create"),
		webapp.WithPermission("vehicleGroup.create"),
		webapp.WithService("VehicleGroup", "Create"),
		webapp.WithBinder(vehicleGroupCreateBinder()),
		webapp.WithSuccessCode(http.StatusCreated),
	)

	api.GET(
		"/vehicle-groups",
		webapp.WithName("vehicleGroup.list"),
		webapp.WithPermission("vehicleGroup.list"),
		webapp.WithService("VehicleGroup", "List"),
		webapp.WithBinder(webapp.CollectionParamsBinder()),
	)

	api.GET(
		"/vehicle-groups/{id}",
		webapp.WithName("vehicleGroup.detail"),
		webapp.WithPermission("vehicleGroup.detail"),
		webapp.WithService("VehicleGroup", "Detail"),
		webapp.WithBinder(webapp.PathValueBinder[int]("id")),
	)

	api.PATCH(
		"/vehicle-groups/{id}",
		webapp.WithName("vehicleGroup.update"),
		webapp.WithPermission("vehicleGroup.update"),
		webapp.WithService("VehicleGroup", "Update"),
		webapp.WithBinder(webapp.UpdateByPathKeysBinder[*models.VehicleGroupKey, *models.VehicleGroup]("id")),
	)

	api.DELETE(
		"/vehicle-groups/{id}",
		webapp.WithName("vehicleGroup.delete"),
		webapp.WithPermission("vehicleGroup.delete"),
		webapp.WithService("VehicleGroup", "Delete"),
		webapp.WithBinder(webapp.PathValueBinder[int]("id")),
	)
}

func vehicleGroupCreateBinder() webapp.Binder {
	return func(r *http.Request) (any, error) {
		var input models.VehicleGroupCreateInput
		if err := json.NewDecoder(r.Body).Decode(&input); err != nil {
			return nil, fmt.Errorf("decode vehicle group create request: %w", err)
		}

		return input, nil
	}
}
