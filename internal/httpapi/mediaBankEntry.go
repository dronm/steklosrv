package httpapi

import (
	"net/http"
	"strings"

	"github.com/dronm/steklomarket/internal/models"
	"github.com/dronm/webapp"
)

func mediaBankEntryRoutes(api *webapp.Group) {
	api.GET(
		"/media-bank-categories",
		webapp.WithName("mediaBankEntry.categories"),
		webapp.WithPermission("mediaBankEntry.list"),
		webapp.WithService("MediaBankEntry", "Categories"),
		webapp.WithBinder(func(r *http.Request) (any, error) {
			return strings.TrimSpace(r.URL.Query().Get("q")), nil
		}),
	)

	api.POST(
		"/media-bank-entries",
		webapp.WithName("mediaBankEntry.create"),
		webapp.WithPermission("mediaBankEntry.create"),
		webapp.WithService("MediaBankEntry", "Create"),
		webapp.WithBinder(webapp.InsertInputBinder[*models.MediaBankEntryCreate]()),
		webapp.WithSuccessCode(http.StatusCreated),
	)

	api.GET(
		"/media-bank-entries",
		webapp.WithName("mediaBankEntry.list"),
		webapp.WithPermission("mediaBankEntry.list"),
		webapp.WithService("MediaBankEntry", "List"),
		webapp.WithBinder(webapp.CollectionParamsBinder()),
	)

	api.GET(
		"/media-bank-entries/{code}",
		webapp.WithName("mediaBankEntry.detail"),
		webapp.WithPermission("mediaBankEntry.detail"),
		webapp.WithService("MediaBankEntry", "Detail"),
		webapp.WithBinder(webapp.PathValueBinder[string]("code")),
	)

	api.GET(
		"/media-bank-entries/{code}/resolve",
		webapp.WithName("mediaBankEntry.resolve"),
		webapp.WithPermission("mediaBankEntry.detail"),
		webapp.WithService("MediaBankEntry", "Resolve"),
		webapp.WithBinder(webapp.PathValueBinder[string]("code")),
	)

	api.PATCH(
		"/media-bank-entries/{code}",
		webapp.WithName("mediaBankEntry.update"),
		webapp.WithPermission("mediaBankEntry.update"),
		webapp.WithService("MediaBankEntry", "Update"),
		webapp.WithBinder(webapp.UpdateByPathKeysBinder[*models.MediaBankEntryKey, *models.MediaBankEntryPatch]("code")),
	)

	api.DELETE(
		"/media-bank-entries/{code}",
		webapp.WithName("mediaBankEntry.delete"),
		webapp.WithPermission("mediaBankEntry.delete"),
		webapp.WithService("MediaBankEntry", "Delete"),
		webapp.WithBinder(webapp.PathValueBinder[string]("code")),
	)
}
