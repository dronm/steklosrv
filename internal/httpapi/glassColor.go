package httpapi

import (
	"net/http"

	"github.com/dronm/steklomarket/internal/models"
	"github.com/dronm/webapp"
)

func glassColorRoutes(api *webapp.Group) {
	api.POST(
		"/glass-colors",
		webapp.WithName("glassColor.create"),
		webapp.WithPermission("glassColor.create"),
		webapp.WithService("GlassColor", "Create"),
		webapp.WithBinder(webapp.InsertInputBinder[*models.GlassColor]()),
		webapp.WithSuccessCode(http.StatusCreated),
	)

	api.GET(
		"/glass-colors",
		webapp.WithName("glassColor.list"),
		webapp.WithPermission("glassColor.list"),
		webapp.WithService("GlassColor", "List"),
		webapp.WithBinder(webapp.CollectionParamsBinder()),
	)

	api.GET(
		"/glass-colors/{code}",
		webapp.WithName("glassColor.detail"),
		webapp.WithPermission("glassColor.detail"),
		webapp.WithService("GlassColor", "Detail"),
		webapp.WithBinder(webapp.PathValueBinder[string]("code")),
	)

	api.PATCH(
		"/glass-colors/{code}",
		webapp.WithName("glassColor.update"),
		webapp.WithPermission("glassColor.update"),
		webapp.WithService("GlassColor", "Update"),
		webapp.WithBinder(webapp.UpdateByPathKeysBinder[*models.GlassColorKey, *models.GlassColor]("code")),
	)

	api.DELETE(
		"/glass-colors/{code}",
		webapp.WithName("glassColor.delete"),
		webapp.WithPermission("glassColor.delete"),
		webapp.WithService("GlassColor", "Delete"),
		webapp.WithBinder(webapp.PathValueBinder[string]("code")),
	)
}
