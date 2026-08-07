package httpapi

import (
	"net/http"

	"github.com/dronm/steklomarket/internal/models"
	"github.com/dronm/webapp"
)

func productKindRoutes(api *webapp.Group) {
	api.POST(
		"/product-kinds",
		webapp.WithName("productKind.create"),
		webapp.WithPermission("productKind.create"),
		webapp.WithService("ProductKind", "Create"),
		webapp.WithBinder(webapp.InsertInputBinder[*models.ProductKind]()),
		webapp.WithSuccessCode(http.StatusCreated),
	)

	api.GET(
		"/product-kinds",
		webapp.WithName("productKind.list"),
		webapp.WithPermission("productKind.list"),
		webapp.WithService("ProductKind", "List"),
		webapp.WithBinder(webapp.CollectionParamsBinder()),
	)

	api.GET(
		"/product-kinds/{id}",
		webapp.WithName("productKind.detail"),
		webapp.WithPermission("productKind.detail"),
		webapp.WithService("ProductKind", "Detail"),
		webapp.WithBinder(webapp.PathValueBinder[int]("id")),
	)

	api.PATCH(
		"/product-kinds/{id}",
		webapp.WithName("productKind.update"),
		webapp.WithPermission("productKind.update"),
		webapp.WithService("ProductKind", "Update"),
		webapp.WithBinder(webapp.UpdateByPathKeysBinder[*models.ProductKindKey, *models.ProductKind]("id")),
	)

	api.DELETE(
		"/product-kinds/{id}",
		webapp.WithName("productKind.delete"),
		webapp.WithPermission("productKind.delete"),
		webapp.WithService("ProductKind", "Delete"),
		webapp.WithBinder(webapp.PathValueBinder[int]("id")),
	)
}
