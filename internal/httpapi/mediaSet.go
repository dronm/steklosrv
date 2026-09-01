package httpapi

import (
	"net/http"

	"github.com/dronm/steklomarket/internal/models"
	"github.com/dronm/webapp"
)

func mediaSetRoutes(api *webapp.Group) {
	api.POST(
		"/media-sets",
		webapp.WithName("mediaSet.create"),
		webapp.WithPermission("mediaSet.create"),
		webapp.WithService("MediaSet", "Create"),
		webapp.WithBinder(webapp.InsertInputBinder[*models.MediaSet]()),
		webapp.WithSuccessCode(http.StatusCreated),
	)

	api.GET(
		"/media-sets",
		webapp.WithName("mediaSet.list"),
		webapp.WithPermission("mediaSet.list"),
		webapp.WithService("MediaSet", "List"),
		webapp.WithBinder(webapp.CollectionParamsBinder()),
	)

	api.GET(
		"/media-sets/{id}",
		webapp.WithName("mediaSet.detail"),
		webapp.WithPermission("mediaSet.detail"),
		webapp.WithService("MediaSet", "Detail"),
		webapp.WithBinder(webapp.PathValueBinder[int]("id")),
	)

	api.PATCH(
		"/media-sets/{id}",
		webapp.WithName("mediaSet.update"),
		webapp.WithPermission("mediaSet.update"),
		webapp.WithService("MediaSet", "Update"),
		webapp.WithBinder(webapp.UpdateByPathKeysBinder[*models.MediaSetKey, *models.MediaSet]("id")),
	)

	api.DELETE(
		"/media-sets/{id}",
		webapp.WithName("mediaSet.delete"),
		webapp.WithPermission("mediaSet.delete"),
		webapp.WithService("MediaSet", "Delete"),
		webapp.WithBinder(webapp.PathValueBinder[int]("id")),
	)
}
