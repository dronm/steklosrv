package httpapi

import (
	"net/http"

	"github.com/dronm/steklomarket/internal/models"
	"github.com/dronm/webapp"
)

func vehiclePriceCategoryRoutes(api *webapp.Group) {
	api.POST(
		"/vehicle-price-categories",
		webapp.WithName("vehiclePriceCategory.create"),
		webapp.WithPermission("vehiclePriceCategory.create"),
		webapp.WithService("VehiclePriceCategory", "Create"),
		webapp.WithBinder(webapp.InsertInputBinder[*models.VehiclePriceCategory]()),
		webapp.WithSuccessCode(http.StatusCreated),
	)

	api.GET(
		"/vehicle-price-categories",
		webapp.WithName("vehiclePriceCategory.list"),
		webapp.WithPermission("vehiclePriceCategory.list"),
		webapp.WithService("VehiclePriceCategory", "List"),
		webapp.WithBinder(webapp.CollectionParamsBinder()),
	)

	api.GET(
		"/vehicle-price-categories/{id}",
		webapp.WithName("vehiclePriceCategory.detail"),
		webapp.WithPermission("vehiclePriceCategory.detail"),
		webapp.WithService("VehiclePriceCategory", "Detail"),
		webapp.WithBinder(webapp.PathValueBinder[int]("id")),
	)

	api.PATCH(
		"/vehicle-price-categories/{id}",
		webapp.WithName("vehiclePriceCategory.update"),
		webapp.WithPermission("vehiclePriceCategory.update"),
		webapp.WithService("VehiclePriceCategory", "Update"),
		webapp.WithBinder(webapp.UpdateByPathKeysBinder[*models.VehiclePriceCategoryKey, *models.VehiclePriceCategory]("id")),
	)

	api.DELETE(
		"/vehicle-price-categories/{id}",
		webapp.WithName("vehiclePriceCategory.delete"),
		webapp.WithPermission("vehiclePriceCategory.delete"),
		webapp.WithService("VehiclePriceCategory", "Delete"),
		webapp.WithBinder(webapp.PathValueBinder[int]("id")),
	)
}
