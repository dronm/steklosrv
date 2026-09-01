package httpapi

import (
	"net/http"

	"github.com/dronm/steklomarket/internal/models"
	"github.com/dronm/webapp"
)

func cardTemplateRoutes(api *webapp.Group) {
	api.POST(
		"/card-templates",
		webapp.WithName("cardTemplate.create"),
		webapp.WithPermission("cardTemplate.create"),
		webapp.WithService("CardTemplate", "Create"),
		webapp.WithBinder(webapp.InsertInputBinder[*models.CardTemplate]()),
		webapp.WithSuccessCode(http.StatusCreated),
	)

	api.GET(
		"/card-templates",
		webapp.WithName("cardTemplate.list"),
		webapp.WithPermission("cardTemplate.list"),
		webapp.WithService("CardTemplate", "List"),
		webapp.WithBinder(webapp.CollectionParamsBinder()),
	)

	api.GET(
		"/card-templates/{id}",
		webapp.WithName("cardTemplate.detail"),
		webapp.WithPermission("cardTemplate.detail"),
		webapp.WithService("CardTemplate", "Detail"),
		webapp.WithBinder(webapp.PathValueBinder[int]("id")),
	)

	api.PATCH(
		"/card-templates/{id}",
		webapp.WithName("cardTemplate.update"),
		webapp.WithPermission("cardTemplate.update"),
		webapp.WithService("CardTemplate", "Update"),
		webapp.WithBinder(
			webapp.UpdateByPathKeysBinder[*models.CardTemplateKey, *models.CardTemplate]("id"),
		),
	)

	api.DELETE(
		"/card-templates/{id}",
		webapp.WithName("cardTemplate.delete"),
		webapp.WithPermission("cardTemplate.delete"),
		webapp.WithService("CardTemplate", "Delete"),
		webapp.WithBinder(webapp.PathValueBinder[int]("id")),
	)
}
