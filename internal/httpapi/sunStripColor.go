package httpapi

import (
	"net/http"

	"github.com/dronm/steklomarket/internal/models"
	"github.com/dronm/webapp"
)

func sunStripColorRoutes(api *webapp.Group) {
	api.POST(
		"/sun-strip-colors",
		webapp.WithName("sunStripColor.create"),
		webapp.WithPermission("sunStripColor.create"),
		webapp.WithService("SunStripColor", "Create"),
		webapp.WithBinder(webapp.InsertInputBinder[*models.SunStripColor]()),
		webapp.WithSuccessCode(http.StatusCreated),
	)

	api.GET(
		"/sun-strip-colors",
		webapp.WithName("sunStripColor.list"),
		webapp.WithPermission("sunStripColor.list"),
		webapp.WithService("SunStripColor", "List"),
		webapp.WithBinder(webapp.CollectionParamsBinder()),
	)

	api.GET(
		"/sun-strip-colors/{code}",
		webapp.WithName("sunStripColor.detail"),
		webapp.WithPermission("sunStripColor.detail"),
		webapp.WithService("SunStripColor", "Detail"),
		webapp.WithBinder(webapp.PathValueBinder[string]("code")),
	)

	api.PATCH(
		"/sun-strip-colors/{code}",
		webapp.WithName("sunStripColor.update"),
		webapp.WithPermission("sunStripColor.update"),
		webapp.WithService("SunStripColor", "Update"),
		webapp.WithBinder(webapp.UpdateByPathKeysBinder[*models.SunStripColorKey, *models.SunStripColor]("code")),
	)

	api.DELETE(
		"/sun-strip-colors/{code}",
		webapp.WithName("sunStripColor.delete"),
		webapp.WithPermission("sunStripColor.delete"),
		webapp.WithService("SunStripColor", "Delete"),
		webapp.WithBinder(webapp.PathValueBinder[string]("code")),
	)
}
