package httpapi

import (
	"net/http"

	"github.com/dronm/steklomarket/internal/models"
	"github.com/dronm/webapp"
)

func vehicleRoutes(api *webapp.Group) {
	api.POST(
		"/vehicles",
		webapp.WithName("vehicle.create"),
		webapp.WithPermission("vehicle.create"),
		webapp.WithService("Vehicle", "Create"),
		webapp.WithBinder(webapp.InsertInputBinder[*models.Vehicle]()),
		webapp.WithSuccessCode(http.StatusCreated),
	)

	api.GET(
		"/vehicles",
		webapp.WithName("vehicle.list"),
		webapp.WithPermission("vehicle.list"),
		webapp.WithService("Vehicle", "List"),
		webapp.WithBinder(webapp.CollectionParamsBinder()),
	)

	api.GET(
		"/vehicles/{id}",
		webapp.WithName("vehicle.detail"),
		webapp.WithPermission("vehicle.detail"),
		webapp.WithService("Vehicle", "Detail"),
		webapp.WithBinder(webapp.PathValueBinder[int]("id")),
	)

	api.PATCH(
		"/vehicles/{id}",
		webapp.WithName("vehicle.update"),
		webapp.WithPermission("vehicle.update"),
		webapp.WithService("Vehicle", "Update"),
		webapp.WithBinder(webapp.UpdateByPathKeysBinder[*models.VehicleKey, *models.Vehicle]("id")),
	)

	api.DELETE(
		"/vehicles/{id}",
		webapp.WithName("vehicle.delete"),
		webapp.WithPermission("vehicle.delete"),
		webapp.WithService("Vehicle", "Delete"),
		webapp.WithBinder(webapp.PathValueBinder[int]("id")),
	)
}
