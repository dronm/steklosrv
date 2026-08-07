package httpapi

import (
	"net/http"

	"github.com/dronm/steklomarket/internal/models"
	"github.com/dronm/webapp"
)

func productRoutes(api *webapp.Group) {
	api.POST(
		"/products",
		webapp.WithName("product.create"),
		webapp.WithPermission("product.create"),
		webapp.WithService("Product", "Create"),
		webapp.WithBinder(webapp.InsertInputBinder[*models.Product]()),
		webapp.WithSuccessCode(http.StatusCreated),
	)

	api.GET(
		"/products",
		webapp.WithName("product.list"),
		webapp.WithPermission("product.list"),
		webapp.WithService("Product", "List"),
		webapp.WithBinder(webapp.CollectionParamsBinder()),
	)

	api.GET(
		"/products/{id}/override-state",
		webapp.WithName("product.overrideState"),
		webapp.WithPermission("product.detail"),
		webapp.WithService("Product", "OverrideState"),
		webapp.WithBinder(webapp.PathValueBinder[int]("id")),
	)

	api.GET(
		"/products/{id}",
		webapp.WithName("product.detail"),
		webapp.WithPermission("product.detail"),
		webapp.WithService("Product", "Detail"),
		webapp.WithBinder(webapp.PathValueBinder[int]("id")),
	)

	api.PATCH(
		"/products/{id}/eurocode",
		webapp.WithName("product.changeEurocode"),
		webapp.WithPermission("product.update"),
		webapp.WithService("Product", "ChangeEurocode"),
		webapp.WithBinder(
			webapp.UpdateByPathKeysBinder[
				*models.ProductKey,
				*models.ProductEurocodeChange,
			]("id"),
		),
	)

	api.PATCH(
		"/products/{id}",
		webapp.WithName("product.update"),
		webapp.WithPermission("product.update"),
		webapp.WithService("Product", "Update"),
		webapp.WithBinder(webapp.UpdateByPathKeysBinder[*models.ProductKey, *models.Product]("id")),
	)

	api.DELETE(
		"/products/{id}",
		webapp.WithName("product.delete"),
		webapp.WithPermission("product.delete"),
		webapp.WithService("Product", "Delete"),
		webapp.WithBinder(webapp.PathValueBinder[int]("id")),
	)
}
