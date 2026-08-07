package httpapi

import (
	"net/http"

	"github.com/dronm/steklomarket/internal/models"
	"github.com/dronm/webapp"
)

func productBrandArticleRoutes(api *webapp.Group) {
	api.POST(
		"/product-brand-articles",
		webapp.WithName("productBrandArticle.create"),
		webapp.WithPermission("productBrandArticle.create"),
		webapp.WithService("ProductBrandArticle", "Create"),
		webapp.WithBinder(webapp.InsertInputBinder[*models.ProductBrandArticle]()),
		webapp.WithSuccessCode(http.StatusCreated),
	)

	api.GET(
		"/product-brand-articles",
		webapp.WithName("productBrandArticle.list"),
		webapp.WithPermission("productBrandArticle.list"),
		webapp.WithService("ProductBrandArticle", "List"),
		webapp.WithBinder(webapp.CollectionParamsBinder()),
	)

	api.GET(
		"/product-brand-articles/{id}",
		webapp.WithName("productBrandArticle.detail"),
		webapp.WithPermission("productBrandArticle.detail"),
		webapp.WithService("ProductBrandArticle", "Detail"),
		webapp.WithBinder(webapp.PathValueBinder[int]("id")),
	)

	api.PATCH(
		"/product-brand-articles/{id}",
		webapp.WithName("productBrandArticle.update"),
		webapp.WithPermission("productBrandArticle.update"),
		webapp.WithService("ProductBrandArticle", "Update"),
		webapp.WithBinder(
			webapp.UpdateByPathKeysBinder[
				*models.ProductBrandArticleKey,
				*models.ProductBrandArticle,
			]("id"),
		),
	)

	api.DELETE(
		"/product-brand-articles/{id}",
		webapp.WithName("productBrandArticle.delete"),
		webapp.WithPermission("productBrandArticle.delete"),
		webapp.WithService("ProductBrandArticle", "Delete"),
		webapp.WithBinder(webapp.PathValueBinder[int]("id")),
	)
}
