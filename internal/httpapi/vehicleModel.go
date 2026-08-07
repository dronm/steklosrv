package httpapi

import (
	"net/http"

	"github.com/dronm/steklomarket/internal/models"
	"github.com/dronm/webapp"
)

func vehicleModelRoutes(api *webapp.Group) {
	api.POST(
		"/vehicle-models",
		webapp.WithName("vehicleModel.create"),
		webapp.WithPermission("vehicleModel.create"),
		webapp.WithService("VehicleModel", "Create"),
		webapp.WithBinder(webapp.InsertInputBinder[*models.VehicleModel]()),
		webapp.WithSuccessCode(http.StatusCreated),
	)

	api.GET(
		"/vehicle-models",
		webapp.WithName("vehicleModel.list"),
		webapp.WithPermission("vehicleModel.list"),
		webapp.WithService("VehicleModel", "List"),
		webapp.WithBinder(webapp.CollectionParamsBinder()),
	)

	api.GET(
		"/vehicle-models/{id}",
		webapp.WithName("vehicleModel.detail"),
		webapp.WithPermission("vehicleModel.detail"),
		webapp.WithService("VehicleModel", "Detail"),
		webapp.WithBinder(webapp.PathValueBinder[int]("id")),
	)

	api.PATCH(
		"/vehicle-models/{id}",
		webapp.WithName("vehicleModel.update"),
		webapp.WithPermission("vehicleModel.update"),
		webapp.WithService("VehicleModel", "Update"),
		webapp.WithBinder(webapp.UpdateByPathKeysBinder[*models.VehicleModelKey, *models.VehicleModel]("id")),
	)

	api.DELETE(
		"/vehicle-models/{id}",
		webapp.WithName("vehicleModel.delete"),
		webapp.WithPermission("vehicleModel.delete"),
		webapp.WithService("VehicleModel", "Delete"),
		webapp.WithBinder(webapp.PathValueBinder[int]("id")),
	)
}
