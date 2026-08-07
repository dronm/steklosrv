package httpapi

import (
	"net/http"

	"github.com/dronm/steklomarket/internal/models"
	"github.com/dronm/webapp"
)

func marketPlaceTemplateRoutes(api *webapp.Group) {
	api.POST(
		"/marketplace-templates",
		webapp.WithName("marketPlaceTemplate.create"),
		webapp.WithPermission("marketPlaceTemplate.create"),
		webapp.WithService("MarketPlaceTemplate", "Create"),
		webapp.WithBinder(webapp.InsertInputBinder[*models.MarketPlaceTemplate]()),
		webapp.WithSuccessCode(http.StatusCreated),
	)

	api.GET(
		"/marketplace-templates",
		webapp.WithName("marketPlaceTemplate.list"),
		webapp.WithPermission("marketPlaceTemplate.list"),
		webapp.WithService("MarketPlaceTemplate", "List"),
		webapp.WithBinder(webapp.CollectionParamsBinder()),
	)

	api.GET(
		"/marketplace-templates/{code}",
		webapp.WithName("marketPlaceTemplate.detail"),
		webapp.WithPermission("marketPlaceTemplate.detail"),
		webapp.WithService("MarketPlaceTemplate", "Detail"),
		webapp.WithBinder(webapp.PathValueBinder[string]("code")),
	)

	api.PATCH(
		"/marketplace-templates/{code}",
		webapp.WithName("marketPlaceTemplate.update"),
		webapp.WithPermission("marketPlaceTemplate.update"),
		webapp.WithService("MarketPlaceTemplate", "Update"),
		webapp.WithBinder(webapp.UpdateByPathKeysBinder[*models.MarketPlaceTemplateKey, *models.MarketPlaceTemplate]("code")),
	)

	api.DELETE(
		"/marketplace-templates/{code}",
		webapp.WithName("marketPlaceTemplate.delete"),
		webapp.WithPermission("marketPlaceTemplate.delete"),
		webapp.WithService("MarketPlaceTemplate", "Delete"),
		webapp.WithBinder(webapp.PathValueBinder[string]("code")),
	)
}
