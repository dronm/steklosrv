package httpapi

import (
	"net/http"

	"github.com/dronm/steklomarket/internal/models"
	"github.com/dronm/webapp"
)

func cardBlockLineRoutes(api *webapp.Group) {
	api.POST(
		"/card-block-lines",
		webapp.WithName("cardBlockLine.create"),
		webapp.WithPermission("cardBlockLine.create"),
		webapp.WithService("CardBlockLine", "Create"),
		webapp.WithBinder(webapp.InsertInputBinder[*models.CardBlockLine]()),
		webapp.WithSuccessCode(http.StatusCreated),
	)

	api.GET(
		"/card-block-lines",
		webapp.WithName("cardBlockLine.list"),
		webapp.WithPermission("cardBlockLine.list"),
		webapp.WithService("CardBlockLine", "List"),
		webapp.WithBinder(webapp.CollectionParamsBinder()),
	)

	api.GET(
		"/card-block-lines/{id}",
		webapp.WithName("cardBlockLine.detail"),
		webapp.WithPermission("cardBlockLine.detail"),
		webapp.WithService("CardBlockLine", "Detail"),
		webapp.WithBinder(webapp.PathValueBinder[int]("id")),
	)

	api.PATCH(
		"/card-block-lines/{id}",
		webapp.WithName("cardBlockLine.update"),
		webapp.WithPermission("cardBlockLine.update"),
		webapp.WithService("CardBlockLine", "Update"),
		webapp.WithBinder(
			webapp.UpdateByPathKeysBinder[*models.CardBlockLineKey, *models.CardBlockLine]("id"),
		),
	)

	api.DELETE(
		"/card-block-lines/{id}",
		webapp.WithName("cardBlockLine.delete"),
		webapp.WithPermission("cardBlockLine.delete"),
		webapp.WithService("CardBlockLine", "Delete"),
		webapp.WithBinder(webapp.PathValueBinder[int]("id")),
	)
}
