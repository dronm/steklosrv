package httpapi

import (
	"encoding/json"
	"fmt"
	"net/http"

	"github.com/dronm/steklomarket/internal/models"
	"github.com/dronm/webapp"
)

func applicationRouteRoutes(api *webapp.Group) {
	api.GET(
		"/application-routes",
		webapp.WithName("applicationRoute.list"),
		webapp.WithPermission("applicationRoute.list"),
		webapp.WithService("ApplicationRoute", "List"),
		webapp.WithBinder(webapp.CollectionParamsBinder()),
	)

	api.POST(
		"/application-routes/sync",
		webapp.WithName("applicationRoute.sync"),
		webapp.WithPermission("applicationRoute.sync"),
		webapp.WithService("ApplicationRoute", "Sync"),
		webapp.WithBinder(applicationRouteSyncBinder()),
	)

	api.GET(
		"/application-routes/{id}",
		webapp.WithName("applicationRoute.detail"),
		webapp.WithPermission("applicationRoute.detail"),
		webapp.WithService("ApplicationRoute", "Detail"),
		webapp.WithBinder(webapp.PathValueBinder[int]("id")),
	)

	api.PATCH(
		"/application-routes/{id}",
		webapp.WithName("applicationRoute.update"),
		webapp.WithPermission("applicationRoute.update"),
		webapp.WithService("ApplicationRoute", "Update"),
		webapp.WithBinder(webapp.UpdateByPathKeysBinder[*models.ApplicationRouteKey, *models.ApplicationRoute]("id")),
	)
}

func applicationRouteSyncBinder() webapp.Binder {
	return func(r *http.Request) (any, error) {
		var input models.ApplicationRouteSyncInput
		if err := json.NewDecoder(r.Body).Decode(&input); err != nil {
			return nil, fmt.Errorf("decode application route manifest: %w", err)
		}
		return input, nil
	}
}
