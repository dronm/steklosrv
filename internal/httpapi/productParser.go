package httpapi

import (
	"net/http"

	"github.com/dronm/steklomarket/internal/models"
	"github.com/dronm/webapp"
)

func productParserRoutes(api *webapp.Group) {
	api.POST(
		"/product-parsers",
		webapp.WithName("productParser.create"),
		webapp.WithPermission("productParser.create"),
		webapp.WithService("ProductParser", "Create"),
		webapp.WithBinder(webapp.InsertInputBinder[*models.ProductParser]()),
		webapp.WithSuccessCode(http.StatusCreated),
	)

	api.GET(
		"/product-parsers",
		webapp.WithName("productParser.list"),
		webapp.WithPermission("productParser.list"),
		webapp.WithService("ProductParser", "List"),
		webapp.WithBinder(webapp.CollectionParamsBinder()),
	)

	api.GET(
		"/product-parsers/{id}",
		webapp.WithName("productParser.detail"),
		webapp.WithPermission("productParser.detail"),
		webapp.WithService("ProductParser", "Detail"),
		webapp.WithBinder(webapp.PathValueBinder[string]("id")),
	)

	api.GET(
		"/product-parsers/{id}/status",
		webapp.WithName("productParser.status"),
		webapp.WithPermission("productParser.status"),
		webapp.WithService("ProductParser", "Status"),
		webapp.WithBinder(webapp.PathValueBinder[string]("id")),
	)

	api.POST(
		"/product-parsers/{id}/start",
		webapp.WithName("productParser.start"),
		webapp.WithPermission("productParser.start"),
		webapp.WithService("ProductParser", "Start"),
		webapp.WithBinder(webapp.PathValueBinder[string]("id")),
	)

	api.POST(
		"/product-parsers/{id}/stop",
		webapp.WithName("productParser.stop"),
		webapp.WithPermission("productParser.stop"),
		webapp.WithService("ProductParser", "Stop"),
		webapp.WithBinder(webapp.PathValueBinder[string]("id")),
	)

	api.PATCH(
		"/product-parsers/{id}",
		webapp.WithName("productParser.update"),
		webapp.WithPermission("productParser.update"),
		webapp.WithService("ProductParser", "Update"),
		webapp.WithBinder(webapp.UpdateByPathKeysBinder[*models.ProductParserKey, *models.ProductParser]("id")),
	)

	api.DELETE(
		"/product-parsers/{id}",
		webapp.WithName("productParser.delete"),
		webapp.WithPermission("productParser.delete"),
		webapp.WithService("ProductParser", "Delete"),
		webapp.WithBinder(webapp.PathValueBinder[string]("id")),
	)
}
