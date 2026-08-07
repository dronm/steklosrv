package httpapi

import (
	"net/http"

	"github.com/dronm/steklomarket/internal/models"
	"github.com/dronm/webapp"
)

func vehicleBodyTypeRoutes(api *webapp.Group) {
	api.POST(
		"/vehicle-body-types",
		webapp.WithName("vehicleBodyType.create"),
		webapp.WithPermission("vehicleBodyType.create"),
		webapp.WithService("VehicleBodyType", "Create"),
		webapp.WithBinder(webapp.InsertInputBinder[*models.VehicleBodyType]()),
		webapp.WithSuccessCode(http.StatusCreated),
	)

	api.GET(
		"/vehicle-body-types",
		webapp.WithName("vehicleBodyType.list"),
		webapp.WithPermission("vehicleBodyType.list"),
		webapp.WithService("VehicleBodyType", "List"),
		webapp.WithBinder(webapp.CollectionParamsBinder()),
	)

	api.GET(
		"/vehicle-body-types/{id}",
		webapp.WithName("vehicleBodyType.detail"),
		webapp.WithPermission("vehicleBodyType.detail"),
		webapp.WithService("VehicleBodyType", "Detail"),
		webapp.WithBinder(webapp.PathValueBinder[int]("id")),
	)

	api.PATCH(
		"/vehicle-body-types/{id}",
		webapp.WithName("vehicleBodyType.update"),
		webapp.WithPermission("vehicleBodyType.update"),
		webapp.WithService("VehicleBodyType", "Update"),
		webapp.WithBinder(webapp.UpdateByPathKeysBinder[*models.VehicleBodyTypeKey, *models.VehicleBodyType]("id")),
	)

	api.DELETE(
		"/vehicle-body-types/{id}",
		webapp.WithName("vehicleBodyType.delete"),
		webapp.WithPermission("vehicleBodyType.delete"),
		webapp.WithService("VehicleBodyType", "Delete"),
		webapp.WithBinder(webapp.PathValueBinder[int]("id")),
	)
}
