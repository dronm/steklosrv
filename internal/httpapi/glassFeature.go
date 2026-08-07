package httpapi

import (
	"net/http"

	"github.com/dronm/steklomarket/internal/models"
	"github.com/dronm/webapp"
)

func glassFeatureRoutes(api *webapp.Group) {
	api.POST(
		"/glass-features",
		webapp.WithName("glassFeature.create"),
		webapp.WithPermission("glassFeature.create"),
		webapp.WithService("GlassFeature", "Create"),
		webapp.WithBinder(webapp.InsertInputBinder[*models.GlassFeature]()),
		webapp.WithSuccessCode(http.StatusCreated),
	)

	api.GET(
		"/glass-features",
		webapp.WithName("glassFeature.list"),
		webapp.WithPermission("glassFeature.list"),
		webapp.WithService("GlassFeature", "List"),
		webapp.WithBinder(webapp.CollectionParamsBinder()),
	)

	api.GET(
		"/glass-features/{code}",
		webapp.WithName("glassFeature.detail"),
		webapp.WithPermission("glassFeature.detail"),
		webapp.WithService("GlassFeature", "Detail"),
		webapp.WithBinder(webapp.PathValueBinder[string]("code")),
	)

	api.PATCH(
		"/glass-features/{code}",
		webapp.WithName("glassFeature.update"),
		webapp.WithPermission("glassFeature.update"),
		webapp.WithService("GlassFeature", "Update"),
		webapp.WithBinder(webapp.UpdateByPathKeysBinder[*models.GlassFeatureKey, *models.GlassFeature]("code")),
	)

	api.DELETE(
		"/glass-features/{code}",
		webapp.WithName("glassFeature.delete"),
		webapp.WithPermission("glassFeature.delete"),
		webapp.WithService("GlassFeature", "Delete"),
		webapp.WithBinder(webapp.PathValueBinder[string]("code")),
	)
}
