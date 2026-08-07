package httpapi

import (
	"net/http"

	"github.com/dronm/steklomarket/internal/models"
	"github.com/dronm/webapp"
)

func popularityTypeRoutes(api *webapp.Group) {
	api.POST(
		"/popularity-types",
		webapp.WithName("popularityType.create"),
		webapp.WithPermission("popularityType.create"),
		webapp.WithService("PopularityType", "Create"),
		webapp.WithBinder(webapp.InsertInputBinder[*models.PopularityType]()),
		webapp.WithSuccessCode(http.StatusCreated),
	)

	api.GET(
		"/popularity-types",
		webapp.WithName("popularityType.list"),
		webapp.WithPermission("popularityType.list"),
		webapp.WithService("PopularityType", "List"),
		webapp.WithBinder(webapp.CollectionParamsBinder()),
	)

	api.GET(
		"/popularity-types/{id}",
		webapp.WithName("popularityType.detail"),
		webapp.WithPermission("popularityType.detail"),
		webapp.WithService("PopularityType", "Detail"),
		webapp.WithBinder(webapp.PathValueBinder[int]("id")),
	)

	api.PATCH(
		"/popularity-types/{id}",
		webapp.WithName("popularityType.update"),
		webapp.WithPermission("popularityType.update"),
		webapp.WithService("PopularityType", "Update"),
		webapp.WithBinder(webapp.UpdateByPathKeysBinder[*models.PopularityTypeKey, *models.PopularityType]("id")),
	)

	api.DELETE(
		"/popularity-types/{id}",
		webapp.WithName("popularityType.delete"),
		webapp.WithPermission("popularityType.delete"),
		webapp.WithService("PopularityType", "Delete"),
		webapp.WithBinder(webapp.PathValueBinder[int]("id")),
	)
}
