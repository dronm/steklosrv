package httpapi

import (
	"net/http"

	"github.com/dronm/steklomarket/internal/models"
	"github.com/dronm/webapp"
)

func glassManufacturingTypeRoutes(api *webapp.Group) {
	api.POST(
		"/glass-manufacturing-types",
		webapp.WithName("glassManufacturingType.create"),
		webapp.WithPermission("glassManufacturingType.create"),
		webapp.WithService("GlassManufacturingType", "Create"),
		webapp.WithBinder(webapp.InsertInputBinder[*models.GlassManufacturingType]()),
		webapp.WithSuccessCode(http.StatusCreated),
	)

	api.GET(
		"/glass-manufacturing-types",
		webapp.WithName("glassManufacturingType.list"),
		webapp.WithPermission("glassManufacturingType.list"),
		webapp.WithService("GlassManufacturingType", "List"),
		webapp.WithBinder(webapp.CollectionParamsBinder()),
	)

	api.GET(
		"/glass-manufacturing-types/{code}",
		webapp.WithName("glassManufacturingType.detail"),
		webapp.WithPermission("glassManufacturingType.detail"),
		webapp.WithService("GlassManufacturingType", "Detail"),
		webapp.WithBinder(webapp.PathValueBinder[string]("code")),
	)

	api.PATCH(
		"/glass-manufacturing-types/{code}",
		webapp.WithName("glassManufacturingType.update"),
		webapp.WithPermission("glassManufacturingType.update"),
		webapp.WithService("GlassManufacturingType", "Update"),
		webapp.WithBinder(webapp.UpdateByPathKeysBinder[*models.GlassManufacturingTypeKey, *models.GlassManufacturingType]("code")),
	)

	api.DELETE(
		"/glass-manufacturing-types/{code}",
		webapp.WithName("glassManufacturingType.delete"),
		webapp.WithPermission("glassManufacturingType.delete"),
		webapp.WithService("GlassManufacturingType", "Delete"),
		webapp.WithBinder(webapp.PathValueBinder[string]("code")),
	)
}
