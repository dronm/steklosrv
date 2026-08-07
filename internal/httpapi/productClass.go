package httpapi

import (
	"net/http"

	"github.com/dronm/steklomarket/internal/models"
	"github.com/dronm/webapp"
)

func productClassRoutes(api *webapp.Group) {
	api.POST(
		"/product-classes",
		webapp.WithName("productClass.create"),
		webapp.WithPermission("productClass.create"),
		webapp.WithService("ProductClass", "Create"),
		webapp.WithBinder(webapp.InsertInputBinder[*models.ProductClass]()),
		webapp.WithSuccessCode(http.StatusCreated),
	)

	api.GET(
		"/product-classes",
		webapp.WithName("productClass.list"),
		webapp.WithPermission("productClass.list"),
		webapp.WithService("ProductClass", "List"),
		webapp.WithBinder(webapp.CollectionParamsBinder()),
	)

	api.GET(
		"/product-classes/{id}",
		webapp.WithName("productClass.detail"),
		webapp.WithPermission("productClass.detail"),
		webapp.WithService("ProductClass", "Detail"),
		webapp.WithBinder(webapp.PathValueBinder[int]("id")),
	)

	api.PATCH(
		"/product-classes/{id}",
		webapp.WithName("productClass.update"),
		webapp.WithPermission("productClass.update"),
		webapp.WithService("ProductClass", "Update"),
		webapp.WithBinder(webapp.UpdateByPathKeysBinder[*models.ProductClassKey, *models.ProductClass]("id")),
	)

	api.DELETE(
		"/product-classes/{id}",
		webapp.WithName("productClass.delete"),
		webapp.WithPermission("productClass.delete"),
		webapp.WithService("ProductClass", "Delete"),
		webapp.WithBinder(webapp.PathValueBinder[int]("id")),
	)
}
