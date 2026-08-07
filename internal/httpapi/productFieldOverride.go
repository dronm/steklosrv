package httpapi

import (
	"net/http"

	"github.com/dronm/steklomarket/internal/models"
	"github.com/dronm/webapp"
)

func productFieldOverrideRoutes(api *webapp.Group) {
	api.POST(
		"/product-field-overrides",
		webapp.WithName("productFieldOverride.create"),
		webapp.WithPermission("productFieldOverride.create"),
		webapp.WithService("ProductFieldOverride", "Create"),
		webapp.WithBinder(webapp.InsertInputBinder[*models.ProductFieldOverride]()),
		webapp.WithSuccessCode(http.StatusCreated),
	)

	api.GET(
		"/product-field-overrides",
		webapp.WithName("productFieldOverride.list"),
		webapp.WithPermission("productFieldOverride.list"),
		webapp.WithService("ProductFieldOverride", "List"),
		webapp.WithBinder(webapp.CollectionParamsBinder()),
	)

	api.GET(
		"/product-field-overrides/{id}",
		webapp.WithName("productFieldOverride.detail"),
		webapp.WithPermission("productFieldOverride.detail"),
		webapp.WithService("ProductFieldOverride", "Detail"),
		webapp.WithBinder(webapp.PathValueBinder[int]("id")),
	)

	api.PATCH(
		"/product-field-overrides/{id}",
		webapp.WithName("productFieldOverride.update"),
		webapp.WithPermission("productFieldOverride.update"),
		webapp.WithService("ProductFieldOverride", "Update"),
		webapp.WithBinder(
			webapp.UpdateByPathKeysBinder[
				*models.ProductFieldOverrideKey,
				*models.ProductFieldOverride,
			]("id"),
		),
	)

	api.DELETE(
		"/product-field-overrides/{id}",
		webapp.WithName("productFieldOverride.delete"),
		webapp.WithPermission("productFieldOverride.delete"),
		webapp.WithService("ProductFieldOverride", "Delete"),
		webapp.WithBinder(webapp.PathValueBinder[int]("id")),
	)
}
