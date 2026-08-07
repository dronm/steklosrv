package httpapi

import (
	"net/http"

	"github.com/dronm/steklomarket/internal/models"
	"github.com/dronm/webapp"
)

func vehicleBodyNameRoutes(api *webapp.Group) {
	api.POST(
		"/vehicle-body-names",
		webapp.WithName("vehicleBodyName.create"),
		webapp.WithPermission("vehicleBodyName.create"),
		webapp.WithService("VehicleBodyName", "Create"),
		webapp.WithBinder(webapp.InsertInputBinder[*models.VehicleBodyName]()),
		webapp.WithSuccessCode(http.StatusCreated),
	)

	api.GET(
		"/vehicle-body-names",
		webapp.WithName("vehicleBodyName.list"),
		webapp.WithPermission("vehicleBodyName.list"),
		webapp.WithService("VehicleBodyName", "List"),
		webapp.WithBinder(webapp.CollectionParamsBinder()),
	)

	api.GET(
		"/vehicle-body-names/{id}",
		webapp.WithName("vehicleBodyName.detail"),
		webapp.WithPermission("vehicleBodyName.detail"),
		webapp.WithService("VehicleBodyName", "Detail"),
		webapp.WithBinder(webapp.PathValueBinder[int]("id")),
	)

	api.PATCH(
		"/vehicle-body-names/{id}",
		webapp.WithName("vehicleBodyName.update"),
		webapp.WithPermission("vehicleBodyName.update"),
		webapp.WithService("VehicleBodyName", "Update"),
		webapp.WithBinder(webapp.UpdateByPathKeysBinder[*models.VehicleBodyNameKey, *models.VehicleBodyName]("id")),
	)

	api.DELETE(
		"/vehicle-body-names/{id}",
		webapp.WithName("vehicleBodyName.delete"),
		webapp.WithPermission("vehicleBodyName.delete"),
		webapp.WithService("VehicleBodyName", "Delete"),
		webapp.WithBinder(webapp.PathValueBinder[int]("id")),
	)
}
