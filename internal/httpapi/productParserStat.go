package httpapi

import (
	"net/http"

	"github.com/dronm/steklomarket/internal/models"
	"github.com/dronm/webapp"
)

func productParserStatRoutes(api *webapp.Group) {
	api.POST(
		"/product-parser-stats",
		webapp.WithName("productParserStat.create"),
		webapp.WithPermission("productParserStat.create"),
		webapp.WithService("ProductParserStat", "Create"),
		webapp.WithBinder(webapp.InsertInputBinder[*models.ProductParserStat]()),
		webapp.WithSuccessCode(http.StatusCreated),
	)

	api.GET(
		"/product-parser-stats",
		webapp.WithName("productParserStat.list"),
		webapp.WithPermission("productParserStat.list"),
		webapp.WithService("ProductParserStat", "List"),
		webapp.WithBinder(webapp.CollectionParamsBinder()),
	)

	api.GET(
		"/product-parser-stats/{id}",
		webapp.WithName("productParserStat.detail"),
		webapp.WithPermission("productParserStat.detail"),
		webapp.WithService("ProductParserStat", "Detail"),
		webapp.WithBinder(webapp.PathValueBinder[int]("id")),
	)

	api.PATCH(
		"/product-parser-stats/{id}",
		webapp.WithName("productParserStat.update"),
		webapp.WithPermission("productParserStat.update"),
		webapp.WithService("ProductParserStat", "Update"),
		webapp.WithBinder(webapp.UpdateByPathKeysBinder[*models.ProductParserStatKey, *models.ProductParserStat]("id")),
	)

	api.DELETE(
		"/product-parser-stats/{id}",
		webapp.WithName("productParserStat.delete"),
		webapp.WithPermission("productParserStat.delete"),
		webapp.WithService("ProductParserStat", "Delete"),
		webapp.WithBinder(webapp.PathValueBinder[int]("id")),
	)
}
