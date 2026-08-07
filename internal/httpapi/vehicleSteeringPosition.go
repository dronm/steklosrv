package httpapi

import (
	"net/http"

	"github.com/dronm/steklomarket/internal/models"
	"github.com/dronm/webapp"
)

func vehicleSteeringPositionRoutes(api *webapp.Group) {
	api.POST(
		"/vehicle-steering-positions",
		webapp.WithName("vehicleSteeringPosition.create"),
		webapp.WithPermission("vehicleSteeringPosition.create"),
		webapp.WithService("VehicleSteeringPosition", "Create"),
		webapp.WithBinder(webapp.InsertInputBinder[*models.VehicleSteeringPosition]()),
		webapp.WithSuccessCode(http.StatusCreated),
	)

	api.GET(
		"/vehicle-steering-positions",
		webapp.WithName("vehicleSteeringPosition.list"),
		webapp.WithPermission("vehicleSteeringPosition.list"),
		webapp.WithService("VehicleSteeringPosition", "List"),
		webapp.WithBinder(webapp.CollectionParamsBinder()),
	)

	api.GET(
		"/vehicle-steering-positions/{code}",
		webapp.WithName("vehicleSteeringPosition.detail"),
		webapp.WithPermission("vehicleSteeringPosition.detail"),
		webapp.WithService("VehicleSteeringPosition", "Detail"),
		webapp.WithBinder(webapp.PathValueBinder[string]("code")),
	)

	api.PATCH(
		"/vehicle-steering-positions/{code}",
		webapp.WithName("vehicleSteeringPosition.update"),
		webapp.WithPermission("vehicleSteeringPosition.update"),
		webapp.WithService("VehicleSteeringPosition", "Update"),
		webapp.WithBinder(webapp.UpdateByPathKeysBinder[*models.VehicleSteeringPositionKey, *models.VehicleSteeringPosition]("code")),
	)

	api.DELETE(
		"/vehicle-steering-positions/{code}",
		webapp.WithName("vehicleSteeringPosition.delete"),
		webapp.WithPermission("vehicleSteeringPosition.delete"),
		webapp.WithService("VehicleSteeringPosition", "Delete"),
		webapp.WithBinder(webapp.PathValueBinder[string]("code")),
	)
}
