package httpapi

import (
	"github.com/dronm/webapp"
)

func productParseResultRoutes(api *webapp.Group) {
	api.GET(
		"/product-parse-results",
		webapp.WithName("productParseResult.list"),
		webapp.WithPermission("productParseResult.list"),
		webapp.WithService("ProductParseResult", "List"),
		webapp.WithBinder(webapp.CollectionParamsBinder()),
	)

	api.GET(
		"/product-parse-results/{id}",
		webapp.WithName("productParseResult.detail"),
		webapp.WithPermission("productParseResult.detail"),
		webapp.WithService("ProductParseResult", "Detail"),
		webapp.WithBinder(webapp.PathValueBinder[int]("id")),
	)
}
