package httpapi

import (
	"net/http"

	"github.com/dronm/steklomarket/internal/models"
	"github.com/dronm/webapp"
)

func glassFeatureParameterRoutes(api *webapp.Group) {
	api.POST(
		"/glass-feature-parameters",
		webapp.WithName("glassFeatureParameter.create"),
		webapp.WithPermission("glassFeatureParameter.create"),
		webapp.WithService("GlassFeatureParameter", "Create"),
		webapp.WithBinder(webapp.InsertInputBinder[*models.GlassFeatureParameter]()),
		webapp.WithSuccessCode(http.StatusCreated),
	)
	api.GET(
		"/glass-feature-parameters",
		webapp.WithName("glassFeatureParameter.list"),
		webapp.WithPermission("glassFeatureParameter.list"),
		webapp.WithService("GlassFeatureParameter", "List"),
		webapp.WithBinder(webapp.CollectionParamsBinder()),
	)
	api.GET(
		"/glass-feature-parameters/{code}",
		webapp.WithName("glassFeatureParameter.detail"),
		webapp.WithPermission("glassFeatureParameter.detail"),
		webapp.WithService("GlassFeatureParameter", "Detail"),
		webapp.WithBinder(webapp.PathValueBinder[string]("code")),
	)
	api.PATCH(
		"/glass-feature-parameters/{code}",
		webapp.WithName("glassFeatureParameter.update"),
		webapp.WithPermission("glassFeatureParameter.update"),
		webapp.WithService("GlassFeatureParameter", "Update"),
		webapp.WithBinder(webapp.UpdateByPathKeysBinder[*models.GlassFeatureParameterKey, *models.GlassFeatureParameter]("code")),
	)
	api.DELETE(
		"/glass-feature-parameters/{code}",
		webapp.WithName("glassFeatureParameter.delete"),
		webapp.WithPermission("glassFeatureParameter.delete"),
		webapp.WithService("GlassFeatureParameter", "Delete"),
		webapp.WithBinder(webapp.PathValueBinder[string]("code")),
	)
}

func glassFeatureParameterFeatureRoutes(api *webapp.Group) {
	api.POST(
		"/glass-feature-parameter-features",
		webapp.WithName("glassFeatureParameterFeature.create"),
		webapp.WithPermission("glassFeatureParameterFeature.create"),
		webapp.WithService("GlassFeatureParameterFeature", "Create"),
		webapp.WithBinder(webapp.InsertInputBinder[*models.GlassFeatureParameterFeature]()),
		webapp.WithSuccessCode(http.StatusCreated),
	)
	api.GET(
		"/glass-feature-parameter-features",
		webapp.WithName("glassFeatureParameterFeature.list"),
		webapp.WithPermission("glassFeatureParameterFeature.list"),
		webapp.WithService("GlassFeatureParameterFeature", "List"),
		webapp.WithBinder(webapp.CollectionParamsBinder()),
	)
	api.GET(
		"/glass-feature-parameter-features/{id}",
		webapp.WithName("glassFeatureParameterFeature.detail"),
		webapp.WithPermission("glassFeatureParameterFeature.detail"),
		webapp.WithService("GlassFeatureParameterFeature", "Detail"),
		webapp.WithBinder(webapp.PathValueBinder[int]("id")),
	)
	api.PATCH(
		"/glass-feature-parameter-features/{id}",
		webapp.WithName("glassFeatureParameterFeature.update"),
		webapp.WithPermission("glassFeatureParameterFeature.update"),
		webapp.WithService("GlassFeatureParameterFeature", "Update"),
		webapp.WithBinder(webapp.UpdateByPathKeysBinder[*models.GlassFeatureParameterFeatureKey, *models.GlassFeatureParameterFeature]("id")),
	)
	api.DELETE(
		"/glass-feature-parameter-features/{id}",
		webapp.WithName("glassFeatureParameterFeature.delete"),
		webapp.WithPermission("glassFeatureParameterFeature.delete"),
		webapp.WithService("GlassFeatureParameterFeature", "Delete"),
		webapp.WithBinder(webapp.PathValueBinder[int]("id")),
	)
}

func glassFeatureParameterValueRoutes(api *webapp.Group) {
	api.POST(
		"/glass-feature-parameter-values",
		webapp.WithName("glassFeatureParameterValue.create"),
		webapp.WithPermission("glassFeatureParameterValue.create"),
		webapp.WithService("GlassFeatureParameterValue", "Create"),
		webapp.WithBinder(webapp.InsertInputBinder[*models.GlassFeatureParameterValue]()),
		webapp.WithSuccessCode(http.StatusCreated),
	)
	api.GET(
		"/glass-feature-parameter-values",
		webapp.WithName("glassFeatureParameterValue.list"),
		webapp.WithPermission("glassFeatureParameterValue.list"),
		webapp.WithService("GlassFeatureParameterValue", "List"),
		webapp.WithBinder(webapp.CollectionParamsBinder()),
	)
	api.GET(
		"/glass-feature-parameter-values/{id}",
		webapp.WithName("glassFeatureParameterValue.detail"),
		webapp.WithPermission("glassFeatureParameterValue.detail"),
		webapp.WithService("GlassFeatureParameterValue", "Detail"),
		webapp.WithBinder(webapp.PathValueBinder[int]("id")),
	)
	api.PATCH(
		"/glass-feature-parameter-values/{id}",
		webapp.WithName("glassFeatureParameterValue.update"),
		webapp.WithPermission("glassFeatureParameterValue.update"),
		webapp.WithService("GlassFeatureParameterValue", "Update"),
		webapp.WithBinder(webapp.UpdateByPathKeysBinder[*models.GlassFeatureParameterValueKey, *models.GlassFeatureParameterValue]("id")),
	)
	api.DELETE(
		"/glass-feature-parameter-values/{id}",
		webapp.WithName("glassFeatureParameterValue.delete"),
		webapp.WithPermission("glassFeatureParameterValue.delete"),
		webapp.WithService("GlassFeatureParameterValue", "Delete"),
		webapp.WithBinder(webapp.PathValueBinder[int]("id")),
	)
}
