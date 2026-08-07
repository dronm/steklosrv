package httpapi

import (
	"net/http"

	"github.com/dronm/steklomarket/internal/models"
	"github.com/dronm/webapp"
)

func marketPlaceRoutes(api *webapp.Group) {
	api.POST(
		"/marketplaces",
		webapp.WithName("marketPlace.create"),
		webapp.WithPermission("marketPlace.create"),
		webapp.WithService("MarketPlace", "Create"),
		webapp.WithBinder(webapp.InsertInputBinder[*models.MarketPlace]()),
		webapp.WithSuccessCode(http.StatusCreated),
	)

	api.GET(
		"/marketplaces",
		webapp.WithName("marketPlace.list"),
		webapp.WithPermission("marketPlace.list"),
		webapp.WithService("MarketPlace", "List"),
		webapp.WithBinder(webapp.CollectionParamsBinder()),
	)

	api.GET(
		"/marketplaces/{code}",
		webapp.WithName("marketPlace.detail"),
		webapp.WithPermission("marketPlace.detail"),
		webapp.WithService("MarketPlace", "Detail"),
		webapp.WithBinder(webapp.PathValueBinder[string]("code")),
	)

	api.PATCH(
		"/marketplaces/{code}",
		webapp.WithName("marketPlace.update"),
		webapp.WithPermission("marketPlace.update"),
		webapp.WithService("MarketPlace", "Update"),
		webapp.WithBinder(webapp.UpdateByPathKeysBinder[*models.MarketPlaceKey, *models.MarketPlace]("code")),
	)

	api.DELETE(
		"/marketplaces/{code}",
		webapp.WithName("marketPlace.delete"),
		webapp.WithPermission("marketPlace.delete"),
		webapp.WithService("MarketPlace", "Delete"),
		webapp.WithBinder(webapp.PathValueBinder[string]("code")),
	)
}
