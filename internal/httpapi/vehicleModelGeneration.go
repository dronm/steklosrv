package httpapi

import (
	"net/http"

	"github.com/dronm/steklomarket/internal/models"
	"github.com/dronm/webapp"
)

func vehicleModelGenerationRoutes(api *webapp.Group) {
	api.POST(
		"/vehicle-model-generations",
		webapp.WithName("vehicleModelGeneration.create"),
		webapp.WithPermission("vehicleModelGeneration.create"),
		webapp.WithService("VehicleModelGeneration", "Create"),
		webapp.WithBinder(webapp.InsertInputBinder[*models.VehicleModelGeneration]()),
		webapp.WithSuccessCode(http.StatusCreated),
	)

	api.GET(
		"/vehicle-model-generations",
		webapp.WithName("vehicleModelGeneration.list"),
		webapp.WithPermission("vehicleModelGeneration.list"),
		webapp.WithService("VehicleModelGeneration", "List"),
		webapp.WithBinder(webapp.CollectionParamsBinder()),
	)

	api.GET(
		"/vehicle-model-generations/{id}",
		webapp.WithName("vehicleModelGeneration.detail"),
		webapp.WithPermission("vehicleModelGeneration.detail"),
		webapp.WithService("VehicleModelGeneration", "Detail"),
		webapp.WithBinder(webapp.PathValueBinder[int]("id")),
	)

	api.PATCH(
		"/vehicle-model-generations/{id}",
		webapp.WithName("vehicleModelGeneration.update"),
		webapp.WithPermission("vehicleModelGeneration.update"),
		webapp.WithService("VehicleModelGeneration", "Update"),
		webapp.WithBinder(webapp.UpdateByPathKeysBinder[*models.VehicleModelGenerationKey, *models.VehicleModelGeneration]("id")),
	)

	api.DELETE(
		"/vehicle-model-generations/{id}",
		webapp.WithName("vehicleModelGeneration.delete"),
		webapp.WithPermission("vehicleModelGeneration.delete"),
		webapp.WithService("VehicleModelGeneration", "Delete"),
		webapp.WithBinder(webapp.PathValueBinder[int]("id")),
	)
}
