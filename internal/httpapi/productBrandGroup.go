package httpapi

import (
	"net/http"

	"github.com/dronm/steklomarket/internal/models"
	"github.com/dronm/webapp"
)

func productBrandGroupRoutes(api *webapp.Group) {
	api.POST(
		"/product-brand-groups",
		webapp.WithName("productBrandGroup.create"),
		webapp.WithPermission("productBrandGroup.create"),
		webapp.WithService("ProductBrandGroup", "Create"),
		webapp.WithBinder(webapp.InsertInputBinder[*models.ProductBrandGroup]()),
		webapp.WithSuccessCode(http.StatusCreated),
	)

	api.GET(
		"/product-brand-groups",
		webapp.WithName("productBrandGroup.list"),
		webapp.WithPermission("productBrandGroup.list"),
		webapp.WithService("ProductBrandGroup", "List"),
		webapp.WithBinder(webapp.CollectionParamsBinder()),
	)

	api.GET(
		"/product-brand-groups/{id}",
		webapp.WithName("productBrandGroup.detail"),
		webapp.WithPermission("productBrandGroup.detail"),
		webapp.WithService("ProductBrandGroup", "Detail"),
		webapp.WithBinder(webapp.PathValueBinder[int]("id")),
	)

	api.PATCH(
		"/product-brand-groups/{id}",
		webapp.WithName("productBrandGroup.update"),
		webapp.WithPermission("productBrandGroup.update"),
		webapp.WithService("ProductBrandGroup", "Update"),
		webapp.WithBinder(webapp.UpdateByPathKeysBinder[*models.ProductBrandGroupKey, *models.ProductBrandGroup]("id")),
	)

	api.DELETE(
		"/product-brand-groups/{id}",
		webapp.WithName("productBrandGroup.delete"),
		webapp.WithPermission("productBrandGroup.delete"),
		webapp.WithService("ProductBrandGroup", "Delete"),
		webapp.WithBinder(webapp.PathValueBinder[int]("id")),
	)
}
