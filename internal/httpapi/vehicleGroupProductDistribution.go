package httpapi

import (
	"github.com/dronm/webapp"
)

func vehicleGroupProductDistributionRoutes(api *webapp.Group) {
	api.GET(
		"/vehicle-group-product-distributions",
		webapp.WithName("vehicleGroupProductDistribution.list"),
		webapp.WithPermission("vehicleGroupProductDistribution.list"),
		webapp.WithService("VehicleGroupProductDistribution", "List"),
		webapp.WithBinder(webapp.CollectionParamsBinder()),
	)

	api.GET(
		"/vehicle-group-product-distributions/{id}",
		webapp.WithName("vehicleGroupProductDistribution.detail"),
		webapp.WithPermission("vehicleGroupProductDistribution.detail"),
		webapp.WithService("VehicleGroupProductDistribution", "Detail"),
		webapp.WithBinder(webapp.PathValueBinder[int]("id")),
	)
}
