package httpapi

import (
	"net/http"

	"github.com/dronm/steklomarket/internal/models"
	"github.com/dronm/webapp"
)

func eurocodeGlassTypeRoutes(api *webapp.Group) {
	api.POST(
		"/eurocode-glass-types",
		webapp.WithName("eurocodeGlassType.create"),
		webapp.WithPermission("eurocodeGlassType.create"),
		webapp.WithService("EurocodeGlassType", "Create"),
		webapp.WithBinder(webapp.InsertInputBinder[*models.EurocodeGlassType]()),
		webapp.WithSuccessCode(http.StatusCreated),
	)

	api.GET(
		"/eurocode-glass-types",
		webapp.WithName("eurocodeGlassType.list"),
		webapp.WithPermission("eurocodeGlassType.list"),
		webapp.WithService("EurocodeGlassType", "List"),
		webapp.WithBinder(webapp.CollectionParamsBinder()),
	)

	api.GET(
		"/eurocode-glass-types/{code}",
		webapp.WithName("eurocodeGlassType.detail"),
		webapp.WithPermission("eurocodeGlassType.detail"),
		webapp.WithService("EurocodeGlassType", "Detail"),
		webapp.WithBinder(webapp.PathValueBinder[string]("code")),
	)

	api.PATCH(
		"/eurocode-glass-types/{code}",
		webapp.WithName("eurocodeGlassType.update"),
		webapp.WithPermission("eurocodeGlassType.update"),
		webapp.WithService("EurocodeGlassType", "Update"),
		webapp.WithBinder(webapp.UpdateByPathKeysBinder[*models.EurocodeGlassTypeKey, *models.EurocodeGlassType]("code")),
	)

	api.DELETE(
		"/eurocode-glass-types/{code}",
		webapp.WithName("eurocodeGlassType.delete"),
		webapp.WithPermission("eurocodeGlassType.delete"),
		webapp.WithService("EurocodeGlassType", "Delete"),
		webapp.WithBinder(webapp.PathValueBinder[string]("code")),
	)
}
