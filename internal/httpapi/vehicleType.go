package httpapi

import (
	"net/http"

	"github.com/dronm/steklomarket/internal/models"
	"github.com/dronm/webapp"
)

func vehicleTypeRoutes(api *webapp.Group) {
	api.POST(
		"/vehicle-types",
		webapp.WithName("vehicleType.create"),
		webapp.WithPermission("vehicleType.create"),
		webapp.WithService("VehicleType", "Create"),
		webapp.WithBinder(webapp.InsertInputBinder[*models.VehicleType]()),
		webapp.WithSuccessCode(http.StatusCreated),
	)

	api.GET(
		"/vehicle-types",
		webapp.WithName("vehicleType.list"),
		webapp.WithPermission("vehicleType.list"),
		webapp.WithService("VehicleType", "List"),
		webapp.WithBinder(webapp.CollectionParamsBinder()),
	)

	api.GET(
		"/vehicle-types/{id}",
		webapp.WithName("vehicleType.detail"),
		webapp.WithPermission("vehicleType.detail"),
		webapp.WithService("VehicleType", "Detail"),
		webapp.WithBinder(webapp.PathValueBinder[int]("id")),
	)

	api.PATCH(
		"/vehicle-types/{id}",
		webapp.WithName("vehicleType.update"),
		webapp.WithPermission("vehicleType.update"),
		webapp.WithService("VehicleType", "Update"),
		webapp.WithBinder(webapp.UpdateByPathKeysBinder[*models.VehicleTypeKey, *models.VehicleType]("id")),
	)

	api.DELETE(
		"/vehicle-types/{id}",
		webapp.WithName("vehicleType.delete"),
		webapp.WithPermission("vehicleType.delete"),
		webapp.WithService("VehicleType", "Delete"),
		webapp.WithBinder(webapp.PathValueBinder[int]("id")),
	)
}
