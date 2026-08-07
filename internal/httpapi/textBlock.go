package httpapi

import (
	"net/http"

	"github.com/dronm/steklomarket/internal/models"
	"github.com/dronm/webapp"
)

func textBlockRoutes(api *webapp.Group) {
	api.POST(
		"/text-blocks",
		webapp.WithName("textBlock.create"),
		webapp.WithPermission("textBlock.create"),
		webapp.WithService("TextBlock", "Create"),
		webapp.WithBinder(webapp.InsertInputBinder[*models.TextBlock]()),
		webapp.WithSuccessCode(http.StatusCreated),
	)

	api.GET(
		"/text-blocks",
		webapp.WithName("textBlock.list"),
		webapp.WithPermission("textBlock.list"),
		webapp.WithService("TextBlock", "List"),
		webapp.WithBinder(webapp.CollectionParamsBinder()),
	)

	api.GET(
		"/text-blocks/{code}",
		webapp.WithName("textBlock.detail"),
		webapp.WithPermission("textBlock.detail"),
		webapp.WithService("TextBlock", "Detail"),
		webapp.WithBinder(webapp.PathValueBinder[string]("code")),
	)

	api.PATCH(
		"/text-blocks/{code}",
		webapp.WithName("textBlock.update"),
		webapp.WithPermission("textBlock.update"),
		webapp.WithService("TextBlock", "Update"),
		webapp.WithBinder(webapp.UpdateByPathKeysBinder[*models.TextBlockKey, *models.TextBlock]("code")),
	)

	api.DELETE(
		"/text-blocks/{code}",
		webapp.WithName("textBlock.delete"),
		webapp.WithPermission("textBlock.delete"),
		webapp.WithService("TextBlock", "Delete"),
		webapp.WithBinder(webapp.PathValueBinder[string]("code")),
	)
}
