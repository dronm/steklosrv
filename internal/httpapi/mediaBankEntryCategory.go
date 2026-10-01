package httpapi

import (
	"net/http"

	"github.com/dronm/steklomarket/internal/models"
	"github.com/dronm/webapp"
)

func mediaBankEntryCategoryRoutes(api *webapp.Group) {
	api.POST(
		"/media-bank-entry-categories",
		webapp.WithName("mediaBankEntryCategory.create"),
		webapp.WithPermission("mediaBankEntryCategory.create"),
		webapp.WithService("MediaBankEntryCategory", "Create"),
		webapp.WithBinder(webapp.InsertInputBinder[*models.MediaBankEntryCategory]()),
		webapp.WithSuccessCode(http.StatusCreated),
	)

	api.GET(
		"/media-bank-entry-categories",
		webapp.WithName("mediaBankEntryCategory.list"),
		webapp.WithPermission("mediaBankEntryCategory.list"),
		webapp.WithService("MediaBankEntryCategory", "List"),
		webapp.WithBinder(webapp.CollectionParamsBinder()),
	)

	api.GET(
		"/media-bank-entry-categories/{id}",
		webapp.WithName("mediaBankEntryCategory.detail"),
		webapp.WithPermission("mediaBankEntryCategory.detail"),
		webapp.WithService("MediaBankEntryCategory", "Detail"),
		webapp.WithBinder(webapp.PathValueBinder[int]("id")),
	)

	api.PATCH(
		"/media-bank-entry-categories/{id}",
		webapp.WithName("mediaBankEntryCategory.update"),
		webapp.WithPermission("mediaBankEntryCategory.update"),
		webapp.WithService("MediaBankEntryCategory", "Update"),
		webapp.WithBinder(webapp.UpdateByPathKeysBinder[*models.MediaBankEntryCategoryKey, *models.MediaBankEntryCategory]("id")),
	)

	api.DELETE(
		"/media-bank-entry-categories/{id}",
		webapp.WithName("mediaBankEntryCategory.delete"),
		webapp.WithPermission("mediaBankEntryCategory.delete"),
		webapp.WithService("MediaBankEntryCategory", "Delete"),
		webapp.WithBinder(webapp.PathValueBinder[int]("id")),
	)
}
