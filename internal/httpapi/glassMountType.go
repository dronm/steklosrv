package httpapi

import (
	"net/http"

	"github.com/dronm/steklomarket/internal/models"
	"github.com/dronm/webapp"
)

func glassMountTypeRoutes(api *webapp.Group) {
	api.POST(
		"/glass-mount-types",
		webapp.WithName("glassMountType.create"),
		webapp.WithPermission("glassMountType.create"),
		webapp.WithService("GlassMountType", "Create"),
		webapp.WithBinder(webapp.InsertInputBinder[*models.GlassMountType]()),
		webapp.WithSuccessCode(http.StatusCreated),
	)

	api.GET(
		"/glass-mount-types",
		webapp.WithName("glassMountType.list"),
		webapp.WithPermission("glassMountType.list"),
		webapp.WithService("GlassMountType", "List"),
		webapp.WithBinder(webapp.CollectionParamsBinder()),
	)

	api.GET(
		"/glass-mount-types/{code}",
		webapp.WithName("glassMountType.detail"),
		webapp.WithPermission("glassMountType.detail"),
		webapp.WithService("GlassMountType", "Detail"),
		webapp.WithBinder(webapp.PathValueBinder[string]("code")),
	)

	api.PATCH(
		"/glass-mount-types/{code}",
		webapp.WithName("glassMountType.update"),
		webapp.WithPermission("glassMountType.update"),
		webapp.WithService("GlassMountType", "Update"),
		webapp.WithBinder(webapp.UpdateByPathKeysBinder[*models.GlassMountTypeKey, *models.GlassMountType]("code")),
	)

	api.DELETE(
		"/glass-mount-types/{code}",
		webapp.WithName("glassMountType.delete"),
		webapp.WithPermission("glassMountType.delete"),
		webapp.WithService("GlassMountType", "Delete"),
		webapp.WithBinder(webapp.PathValueBinder[string]("code")),
	)
}
