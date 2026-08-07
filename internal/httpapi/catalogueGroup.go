package httpapi

import (
	"net/http"

	"github.com/dronm/steklomarket/internal/models"
	"github.com/dronm/webapp"
)

func catalogueGroupRoutes(api *webapp.Group) {
	api.POST(
		"/catalogue-groups",
		webapp.WithName("catalogueGroup.create"),
		webapp.WithPermission("catalogueGroup.create"),
		webapp.WithService("CatalogueGroup", "Create"),
		webapp.WithBinder(webapp.InsertInputBinder[*models.CatalogueGroup]()),
		webapp.WithSuccessCode(http.StatusCreated),
	)

	api.GET(
		"/catalogue-groups",
		webapp.WithName("catalogueGroup.list"),
		webapp.WithPermission("catalogueGroup.list"),
		webapp.WithService("CatalogueGroup", "List"),
		webapp.WithBinder(webapp.CollectionParamsBinder()),
	)

	api.GET(
		"/catalogue-groups/{code}",
		webapp.WithName("catalogueGroup.detail"),
		webapp.WithPermission("catalogueGroup.detail"),
		webapp.WithService("CatalogueGroup", "Detail"),
		webapp.WithBinder(webapp.PathValueBinder[string]("code")),
	)

	api.PATCH(
		"/catalogue-groups/{code}",
		webapp.WithName("catalogueGroup.update"),
		webapp.WithPermission("catalogueGroup.update"),
		webapp.WithService("CatalogueGroup", "Update"),
		webapp.WithBinder(webapp.UpdateByPathKeysBinder[*models.CatalogueGroupKey, *models.CatalogueGroup]("code")),
	)

	api.DELETE(
		"/catalogue-groups/{code}",
		webapp.WithName("catalogueGroup.delete"),
		webapp.WithPermission("catalogueGroup.delete"),
		webapp.WithService("CatalogueGroup", "Delete"),
		webapp.WithBinder(webapp.PathValueBinder[string]("code")),
	)
}
