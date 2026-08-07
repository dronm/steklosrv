package httpapi

import (
	"net/http"

	"github.com/dronm/steklomarket/internal/models"
	"github.com/dronm/webapp"
)

func vehicleRegionRoutes(api *webapp.Group) {
	api.POST(
		"/vehicle-regions",
		webapp.WithName("vehicleRegion.create"),
		webapp.WithPermission("vehicleRegion.create"),
		webapp.WithService("VehicleRegion", "Create"),
		webapp.WithBinder(webapp.InsertInputBinder[*models.VehicleRegion]()),
		webapp.WithSuccessCode(http.StatusCreated),
	)

	api.GET(
		"/vehicle-regions",
		webapp.WithName("vehicleRegion.list"),
		webapp.WithPermission("vehicleRegion.list"),
		webapp.WithService("VehicleRegion", "List"),
		webapp.WithBinder(webapp.CollectionParamsBinder()),
	)

	api.GET(
		"/vehicle-regions/{id}",
		webapp.WithName("vehicleRegion.detail"),
		webapp.WithPermission("vehicleRegion.detail"),
		webapp.WithService("VehicleRegion", "Detail"),
		webapp.WithBinder(webapp.PathValueBinder[int]("id")),
	)

	api.PATCH(
		"/vehicle-regions/{id}",
		webapp.WithName("vehicleRegion.update"),
		webapp.WithPermission("vehicleRegion.update"),
		webapp.WithService("VehicleRegion", "Update"),
		webapp.WithBinder(webapp.UpdateByPathKeysBinder[*models.VehicleRegionKey, *models.VehicleRegion]("id")),
	)

	api.DELETE(
		"/vehicle-regions/{id}",
		webapp.WithName("vehicleRegion.delete"),
		webapp.WithPermission("vehicleRegion.delete"),
		webapp.WithService("VehicleRegion", "Delete"),
		webapp.WithBinder(webapp.PathValueBinder[int]("id")),
	)
}
