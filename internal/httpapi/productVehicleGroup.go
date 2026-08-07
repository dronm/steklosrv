package httpapi

import (
	"github.com/dronm/webapp"
)

func productVehicleGroupRoutes(api *webapp.Group) {
	api.GET(
		"/product-vehicle-groups",
		webapp.WithName("productVehicleGroup.list"),
		webapp.WithPermission("productVehicleGroup.list"),
		webapp.WithService("ProductVehicleGroup", "List"),
		webapp.WithBinder(webapp.CollectionParamsBinder()),
	)

	api.GET(
		"/product-vehicle-groups/{id}",
		webapp.WithName("productVehicleGroup.detail"),
		webapp.WithPermission("productVehicleGroup.detail"),
		webapp.WithService("ProductVehicleGroup", "Detail"),
		webapp.WithBinder(webapp.PathValueBinder[int]("id")),
	)

	api.DELETE(
		"/product-vehicle-groups/{id}",
		webapp.WithName("productVehicleGroup.delete"),
		webapp.WithPermission("productVehicleGroup.delete"),
		webapp.WithService("ProductVehicleGroup", "Delete"),
		webapp.WithBinder(webapp.PathValueBinder[int]("id")),
	)
}
