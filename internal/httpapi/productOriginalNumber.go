package httpapi

import (
	"net/http"

	"github.com/dronm/steklomarket/internal/models"
	"github.com/dronm/webapp"
)

func productOriginalNumberRoutes(api *webapp.Group) {
	api.POST("/product-original-numbers",
		webapp.WithName("productOriginalNumber.create"),
		webapp.WithPermission("productOriginalNumber.create"),
		webapp.WithService("ProductOriginalNumber", "Create"),
		webapp.WithBinder(webapp.InsertInputBinder[*models.ProductOriginalNumber]()),
		webapp.WithSuccessCode(http.StatusCreated),
	)
	api.GET("/product-original-numbers",
		webapp.WithName("productOriginalNumber.list"),
		webapp.WithPermission("productOriginalNumber.list"),
		webapp.WithService("ProductOriginalNumber", "List"),
		webapp.WithBinder(webapp.CollectionParamsBinder()),
	)
	api.GET("/product-original-numbers/{id}",
		webapp.WithName("productOriginalNumber.detail"),
		webapp.WithPermission("productOriginalNumber.detail"),
		webapp.WithService("ProductOriginalNumber", "Detail"),
		webapp.WithBinder(webapp.PathValueBinder[int]("id")),
	)
	api.PATCH("/product-original-numbers/{id}",
		webapp.WithName("productOriginalNumber.update"),
		webapp.WithPermission("productOriginalNumber.update"),
		webapp.WithService("ProductOriginalNumber", "Update"),
		webapp.WithBinder(webapp.UpdateByPathKeysBinder[*models.ProductOriginalNumberKey, *models.ProductOriginalNumber]("id")),
	)
	api.DELETE("/product-original-numbers/{id}",
		webapp.WithName("productOriginalNumber.delete"),
		webapp.WithPermission("productOriginalNumber.delete"),
		webapp.WithService("ProductOriginalNumber", "Delete"),
		webapp.WithBinder(webapp.PathValueBinder[int]("id")),
	)
}
