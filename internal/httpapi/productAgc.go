package httpapi

import (
	"net/http"

	"github.com/dronm/steklomarket/internal/models"
	"github.com/dronm/webapp"
)

func productAgcRoutes(api *webapp.Group) {
	api.POST(
		"/product-agc",
		webapp.WithName("productAgc.create"),
		webapp.WithPermission("productAgc.create"),
		webapp.WithService("ProductAgc", "Create"),
		webapp.WithBinder(webapp.InsertInputBinder[*models.ProductAgc]()),
		webapp.WithSuccessCode(http.StatusCreated),
	)

	api.GET(
		"/product-agc",
		webapp.WithName("productAgc.list"),
		webapp.WithPermission("productAgc.list"),
		webapp.WithService("ProductAgc", "List"),
		webapp.WithBinder(webapp.CollectionParamsBinder()),
	)

	api.GET(
		"/product-agc/{agcCode}",
		webapp.WithName("productAgc.detail"),
		webapp.WithPermission("productAgc.detail"),
		webapp.WithService("ProductAgc", "Detail"),
		webapp.WithBinder(webapp.PathValueBinder[string]("agcCode")),
	)

	api.PATCH(
		"/product-agc/{agcCode}",
		webapp.WithName("productAgc.update"),
		webapp.WithPermission("productAgc.update"),
		webapp.WithService("ProductAgc", "Update"),
		webapp.WithBinder(webapp.UpdateByPathKeysBinder[*models.ProductAgcKey, *models.ProductAgc]("agcCode")),
	)

	api.DELETE(
		"/product-agc/{agcCode}",
		webapp.WithName("productAgc.delete"),
		webapp.WithPermission("productAgc.delete"),
		webapp.WithService("ProductAgc", "Delete"),
		webapp.WithBinder(webapp.PathValueBinder[string]("agcCode")),
	)
}
