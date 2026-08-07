package httpapi

import (
	"net/http"

	"github.com/dronm/steklomarket/internal/models"
	"github.com/dronm/webapp"
)

func productBrandRoutes(api *webapp.Group) {
	api.POST(
		"/product-brands",
		webapp.WithName("productBrand.create"),
		webapp.WithPermission("productBrand.create"),
		webapp.WithService("ProductBrand", "Create"),
		webapp.WithBinder(webapp.InsertInputBinder[*models.ProductBrand]()),
		webapp.WithSuccessCode(http.StatusCreated),
	)

	api.GET(
		"/product-brands",
		webapp.WithName("productBrand.list"),
		webapp.WithPermission("productBrand.list"),
		webapp.WithService("ProductBrand", "List"),
		webapp.WithBinder(webapp.CollectionParamsBinder()),
	)

	api.GET(
		"/product-brands/{id}",
		webapp.WithName("productBrand.detail"),
		webapp.WithPermission("productBrand.detail"),
		webapp.WithService("ProductBrand", "Detail"),
		webapp.WithBinder(webapp.PathValueBinder[int]("id")),
	)

	api.PATCH(
		"/product-brands/{id}",
		webapp.WithName("productBrand.update"),
		webapp.WithPermission("productBrand.update"),
		webapp.WithService("ProductBrand", "Update"),
		webapp.WithBinder(webapp.UpdateByPathKeysBinder[*models.ProductBrandKey, *models.ProductBrand]("id")),
	)

	api.DELETE(
		"/product-brands/{id}",
		webapp.WithName("productBrand.delete"),
		webapp.WithPermission("productBrand.delete"),
		webapp.WithService("ProductBrand", "Delete"),
		webapp.WithBinder(webapp.PathValueBinder[int]("id")),
	)
}
