package httpapi

import (
	"net/http"

	"github.com/dronm/steklomarket/internal/models"
	"github.com/dronm/webapp"
)

func glassChangeRoutes(api *webapp.Group) {
	api.POST(
		"/glass-changes",
		webapp.WithName("glassChange.create"),
		webapp.WithPermission("glassChange.create"),
		webapp.WithService("GlassChange", "Create"),
		webapp.WithBinder(webapp.InsertInputBinder[*models.GlassChange]()),
		webapp.WithSuccessCode(http.StatusCreated),
	)

	api.GET(
		"/glass-changes",
		webapp.WithName("glassChange.list"),
		webapp.WithPermission("glassChange.list"),
		webapp.WithService("GlassChange", "List"),
		webapp.WithBinder(webapp.CollectionParamsBinder()),
	)

	api.GET(
		"/glass-changes/{code}",
		webapp.WithName("glassChange.detail"),
		webapp.WithPermission("glassChange.detail"),
		webapp.WithService("GlassChange", "Detail"),
		webapp.WithBinder(webapp.PathValueBinder[string]("code")),
	)

	api.PATCH(
		"/glass-changes/{code}",
		webapp.WithName("glassChange.update"),
		webapp.WithPermission("glassChange.update"),
		webapp.WithService("GlassChange", "Update"),
		webapp.WithBinder(webapp.UpdateByPathKeysBinder[*models.GlassChangeKey, *models.GlassChange]("code")),
	)

	api.DELETE(
		"/glass-changes/{code}",
		webapp.WithName("glassChange.delete"),
		webapp.WithPermission("glassChange.delete"),
		webapp.WithService("GlassChange", "Delete"),
		webapp.WithBinder(webapp.PathValueBinder[string]("code")),
	)
}
