package httpapi

import (
	"net/http"

	"github.com/dronm/steklomarket/internal/models"
	"github.com/dronm/webapp"
)

func cardBlockRoutes(api *webapp.Group) {
	api.POST(
		"/card-blocks",
		webapp.WithName("cardBlock.create"),
		webapp.WithPermission("cardBlock.create"),
		webapp.WithService("CardBlock", "Create"),
		webapp.WithBinder(webapp.InsertInputBinder[*models.CardBlock]()),
		webapp.WithSuccessCode(http.StatusCreated),
	)

	api.GET(
		"/card-blocks",
		webapp.WithName("cardBlock.list"),
		webapp.WithPermission("cardBlock.list"),
		webapp.WithService("CardBlock", "List"),
		webapp.WithBinder(webapp.CollectionParamsBinder()),
	)

	api.GET(
		"/card-blocks/{id}",
		webapp.WithName("cardBlock.detail"),
		webapp.WithPermission("cardBlock.detail"),
		webapp.WithService("CardBlock", "Detail"),
		webapp.WithBinder(webapp.PathValueBinder[int]("id")),
	)

	api.PATCH(
		"/card-blocks/{id}",
		webapp.WithName("cardBlock.update"),
		webapp.WithPermission("cardBlock.update"),
		webapp.WithService("CardBlock", "Update"),
		webapp.WithBinder(
			webapp.UpdateByPathKeysBinder[*models.CardBlockKey, *models.CardBlock]("id"),
		),
	)

	api.DELETE(
		"/card-blocks/{id}",
		webapp.WithName("cardBlock.delete"),
		webapp.WithPermission("cardBlock.delete"),
		webapp.WithService("CardBlock", "Delete"),
		webapp.WithBinder(webapp.PathValueBinder[int]("id")),
	)
}
