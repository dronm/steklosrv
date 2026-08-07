package httpapi

import (
	"net/http"

	"github.com/dronm/steklomarket/internal/models"
	"github.com/dronm/webapp"
)

func countryRoutes(api *webapp.Group) {
	api.POST(
		"/countries",
		webapp.WithName("country.create"),
		webapp.WithPermission("country.create"),
		webapp.WithService("Country", "Create"),
		webapp.WithBinder(webapp.InsertInputBinder[*models.Country]()),
		webapp.WithSuccessCode(http.StatusCreated),
	)

	api.GET(
		"/countries",
		webapp.WithName("country.list"),
		webapp.WithPermission("country.list"),
		webapp.WithService("Country", "List"),
		webapp.WithBinder(webapp.CollectionParamsBinder()),
	)

	api.GET(
		"/countries/{id}",
		webapp.WithName("country.detail"),
		webapp.WithPermission("country.detail"),
		webapp.WithService("Country", "Detail"),
		webapp.WithBinder(webapp.PathValueBinder[int]("id")),
	)

	api.PATCH(
		"/countries/{id}",
		webapp.WithName("country.update"),
		webapp.WithPermission("country.update"),
		webapp.WithService("Country", "Update"),
		webapp.WithBinder(webapp.UpdateByPathKeysBinder[*models.CountryKey, *models.Country]("id")),
	)

	api.DELETE(
		"/countries/{id}",
		webapp.WithName("country.delete"),
		webapp.WithPermission("country.delete"),
		webapp.WithService("Country", "Delete"),
		webapp.WithBinder(webapp.PathValueBinder[int]("id")),
	)
}
