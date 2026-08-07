package httpapi

import (
	"net/http"

	"github.com/dronm/steklomarket/internal/models"
	"github.com/dronm/webapp"
)

func productFeatureOverrideRoutes(api *webapp.Group) {
	api.POST(
		"/product-feature-overrides",
		webapp.WithName("productFeatureOverride.create"),
		webapp.WithPermission("productFeatureOverride.create"),
		webapp.WithService("ProductFeatureOverride", "Create"),
		webapp.WithBinder(webapp.InsertInputBinder[*models.ProductFeatureOverride]()),
		webapp.WithSuccessCode(http.StatusCreated),
	)

	api.GET(
		"/product-feature-overrides",
		webapp.WithName("productFeatureOverride.list"),
		webapp.WithPermission("productFeatureOverride.list"),
		webapp.WithService("ProductFeatureOverride", "List"),
		webapp.WithBinder(webapp.CollectionParamsBinder()),
	)

	api.GET(
		"/product-feature-overrides/{id}",
		webapp.WithName("productFeatureOverride.detail"),
		webapp.WithPermission("productFeatureOverride.detail"),
		webapp.WithService("ProductFeatureOverride", "Detail"),
		webapp.WithBinder(webapp.PathValueBinder[int]("id")),
	)

	api.PATCH(
		"/product-feature-overrides/{id}",
		webapp.WithName("productFeatureOverride.update"),
		webapp.WithPermission("productFeatureOverride.update"),
		webapp.WithService("ProductFeatureOverride", "Update"),
		webapp.WithBinder(
			webapp.UpdateByPathKeysBinder[
				*models.ProductFeatureOverrideKey,
				*models.ProductFeatureOverride,
			]("id"),
		),
	)

	api.DELETE(
		"/product-feature-overrides/{id}",
		webapp.WithName("productFeatureOverride.delete"),
		webapp.WithPermission("productFeatureOverride.delete"),
		webapp.WithService("ProductFeatureOverride", "Delete"),
		webapp.WithBinder(webapp.PathValueBinder[int]("id")),
	)
}
