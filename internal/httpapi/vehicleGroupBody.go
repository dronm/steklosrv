package httpapi

import (
	"net/http"

	"github.com/dronm/steklomarket/internal/models"
	"github.com/dronm/webapp"
)

func vehicleGroupBodyRoutes(api *webapp.Group) {
	api.GET(
		"/vehicle-groups/{vehicleGroupID}/bodies/analogues",
		webapp.WithName("vehicleGroupBody.analogueList"),
		webapp.WithPermission("vehicleGroupBody.list"),
		webapp.WithService("VehicleGroupBody", "AnalogueList"),
		webapp.WithBinder(vehicleGroupBodyAnalogueListBinder()),
	)

	api.POST(
		"/vehicle-group-bodies",
		webapp.WithName("vehicleGroupBody.create"),
		webapp.WithPermission("vehicleGroupBody.create"),
		webapp.WithService("VehicleGroupBody", "Create"),
		webapp.WithBinder(webapp.InsertInputBinder[*models.VehicleGroupBody]()),
		webapp.WithSuccessCode(http.StatusCreated),
	)

	api.GET(
		"/vehicle-group-bodies/effective",
		webapp.WithName("vehicleGroupBody.effectiveList"),
		webapp.WithPermission("vehicleGroupBody.list"),
		webapp.WithService("VehicleGroupBody", "EffectiveList"),
		webapp.WithBinder(webapp.CollectionParamsBinder()),
	)

	api.GET(
		"/vehicle-group-bodies",
		webapp.WithName("vehicleGroupBody.list"),
		webapp.WithPermission("vehicleGroupBody.list"),
		webapp.WithService("VehicleGroupBody", "List"),
		webapp.WithBinder(webapp.CollectionParamsBinder()),
	)

	api.GET(
		"/vehicle-group-bodies/{id}",
		webapp.WithName("vehicleGroupBody.detail"),
		webapp.WithPermission("vehicleGroupBody.detail"),
		webapp.WithService("VehicleGroupBody", "Detail"),
		webapp.WithBinder(webapp.PathValueBinder[int]("id")),
	)

	api.PATCH(
		"/vehicle-group-bodies/{id}",
		webapp.WithName("vehicleGroupBody.update"),
		webapp.WithPermission("vehicleGroupBody.update"),
		webapp.WithService("VehicleGroupBody", "Update"),
		webapp.WithBinder(webapp.UpdateByPathKeysBinder[*models.VehicleGroupBodyKey, *models.VehicleGroupBody]("id")),
	)

	api.DELETE(
		"/vehicle-group-bodies/{id}",
		webapp.WithName("vehicleGroupBody.delete"),
		webapp.WithPermission("vehicleGroupBody.delete"),
		webapp.WithService("VehicleGroupBody", "Delete"),
		webapp.WithBinder(webapp.PathValueBinder[int]("id")),
	)
}

func vehicleGroupBodyAnalogueListBinder() webapp.Binder {
	return func(r *http.Request) (any, error) {
		vehicleGroupID, err := vehicleGroupIDFromRequest(r)
		if err != nil {
			return nil, err
		}

		return models.VehicleGroupBodyAnalogueListRequest{
			VehicleGroupID: vehicleGroupID,
		}, nil
	}
}
