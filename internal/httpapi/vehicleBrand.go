package httpapi

import (
	"net/http"

	"github.com/dronm/steklomarket/internal/models"
	"github.com/dronm/webapp"
)

func vehicleBrandRoutes(api *webapp.Group) {
	api.POST(
		"/vehicle-brands",
		webapp.WithName("vehicleBrand.create"),
		webapp.WithPermission("vehicleBrand.create"),
		webapp.WithService("VehicleBrand", "Create"),
		webapp.WithBinder(webapp.InsertInputBinder[*models.VehicleBrand]()),
		webapp.WithSuccessCode(http.StatusCreated),
	)

	api.GET(
		"/vehicle-brands",
		webapp.WithName("vehicleBrand.list"),
		webapp.WithPermission("vehicleBrand.list"),
		webapp.WithService("VehicleBrand", "List"),
		webapp.WithBinder(webapp.CollectionParamsBinder()),
	)

	api.GET(
		"/vehicle-brands/{id}",
		webapp.WithName("vehicleBrand.detail"),
		webapp.WithPermission("vehicleBrand.detail"),
		webapp.WithService("VehicleBrand", "Detail"),
		webapp.WithBinder(webapp.PathValueBinder[int]("id")),
	)

	api.PATCH(
		"/vehicle-brands/{id}",
		webapp.WithName("vehicleBrand.update"),
		webapp.WithPermission("vehicleBrand.update"),
		webapp.WithService("VehicleBrand", "Update"),
		webapp.WithBinder(webapp.UpdateByPathKeysBinder[*models.VehicleBrandKey, *models.VehicleBrand]("id")),
	)

	api.DELETE(
		"/vehicle-brands/{id}",
		webapp.WithName("vehicleBrand.delete"),
		webapp.WithPermission("vehicleBrand.delete"),
		webapp.WithService("VehicleBrand", "Delete"),
		webapp.WithBinder(webapp.PathValueBinder[int]("id")),
	)
}
