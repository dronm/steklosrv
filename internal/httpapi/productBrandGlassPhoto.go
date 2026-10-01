package httpapi

import (
	"net/http"

	"github.com/dronm/steklomarket/internal/models"
	"github.com/dronm/webapp"
)

func productBrandGlassPhotoRoutes(api *webapp.Group) {
	api.POST(
		"/product-brand-glass-photos",
		webapp.WithName("productBrandGlassPhoto.create"),
		webapp.WithPermission("productBrandGlassPhoto.create"),
		webapp.WithService("ProductBrandGlassPhoto", "Create"),
		webapp.WithBinder(webapp.InsertInputBinder[*models.ProductBrandGlassPhoto]()),
		webapp.WithSuccessCode(http.StatusCreated),
	)
	api.GET(
		"/product-brand-glass-photos",
		webapp.WithName("productBrandGlassPhoto.list"),
		webapp.WithPermission("productBrandGlassPhoto.list"),
		webapp.WithService("ProductBrandGlassPhoto", "List"),
		webapp.WithBinder(webapp.CollectionParamsBinder()),
	)
	api.GET(
		"/product-brand-glass-photos/{id}",
		webapp.WithName("productBrandGlassPhoto.detail"),
		webapp.WithPermission("productBrandGlassPhoto.detail"),
		webapp.WithService("ProductBrandGlassPhoto", "Detail"),
		webapp.WithBinder(webapp.PathValueBinder[int]("id")),
	)
	api.PATCH(
		"/product-brand-glass-photos/{id}",
		webapp.WithName("productBrandGlassPhoto.update"),
		webapp.WithPermission("productBrandGlassPhoto.update"),
		webapp.WithService("ProductBrandGlassPhoto", "Update"),
		webapp.WithBinder(webapp.UpdateByPathKeysBinder[*models.ProductBrandGlassPhotoKey, *models.ProductBrandGlassPhoto]("id")),
	)
	api.DELETE(
		"/product-brand-glass-photos/{id}",
		webapp.WithName("productBrandGlassPhoto.delete"),
		webapp.WithPermission("productBrandGlassPhoto.delete"),
		webapp.WithService("ProductBrandGlassPhoto", "Delete"),
		webapp.WithBinder(webapp.PathValueBinder[int]("id")),
	)
}
