package httpapi

import (
	"net/http"

	"github.com/dronm/steklomarket/internal/models"
	"github.com/dronm/webapp"
)

func originalManufactureRoutes(api *webapp.Group) {
	api.POST(
		"/original-manufactures",
		webapp.WithName("originalManufacture.create"),
		webapp.WithPermission("originalManufacture.create"),
		webapp.WithService("OriginalManufacture", "Create"),
		webapp.WithBinder(webapp.InsertInputBinder[*models.OriginalManufacture]()),
		webapp.WithSuccessCode(http.StatusCreated),
	)

	api.GET(
		"/original-manufactures",
		webapp.WithName("originalManufacture.list"),
		webapp.WithPermission("originalManufacture.list"),
		webapp.WithService("OriginalManufacture", "List"),
		webapp.WithBinder(webapp.CollectionParamsBinder()),
	)

	api.GET(
		"/original-manufactures/{article_num}",
		webapp.WithName("originalManufacture.detail"),
		webapp.WithPermission("originalManufacture.detail"),
		webapp.WithService("OriginalManufacture", "Detail"),
		webapp.WithBinder(webapp.PathValueBinder[string]("article_num")),
	)

	api.PATCH(
		"/original-manufactures/{article_num}",
		webapp.WithName("originalManufacture.update"),
		webapp.WithPermission("originalManufacture.update"),
		webapp.WithService("OriginalManufacture", "Update"),
		webapp.WithBinder(
			webapp.UpdateByPathKeysBinder[*models.OriginalManufactureKey, *models.OriginalManufacture](
				"article_num",
			),
		),
	)

	api.DELETE(
		"/original-manufactures/{article_num}",
		webapp.WithName("originalManufacture.delete"),
		webapp.WithPermission("originalManufacture.delete"),
		webapp.WithService("OriginalManufacture", "Delete"),
		webapp.WithBinder(webapp.PathValueBinder[string]("article_num")),
	)
}
