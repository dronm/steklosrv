package httpapi

import (
	"net/http"

	"github.com/dronm/steklomarket/internal/models"
	"github.com/dronm/webapp"
)

func vehicleGroupGlassSummaryColumnRoutes(api *webapp.Group) {
	api.POST(
		"/vehicle-group-glass-summary-columns",
		webapp.WithName("vehicleGroupGlassSummaryColumn.create"),
		webapp.WithPermission("vehicleGroupGlassSummaryColumn.create"),
		webapp.WithService("VehicleGroupGlassSummaryColumn", "Create"),
		webapp.WithBinder(webapp.InsertInputBinder[*models.VehicleGroupGlassSummaryColumn]()),
		webapp.WithSuccessCode(http.StatusCreated),
	)

	api.GET(
		"/vehicle-group-glass-summary-columns",
		webapp.WithName("vehicleGroupGlassSummaryColumn.list"),
		webapp.WithPermission("vehicleGroupGlassSummaryColumn.list"),
		webapp.WithService("VehicleGroupGlassSummaryColumn", "List"),
		webapp.WithBinder(webapp.CollectionParamsBinder()),
	)

	api.GET(
		"/vehicle-group-glass-summary-columns/{code}",
		webapp.WithName("vehicleGroupGlassSummaryColumn.detail"),
		webapp.WithPermission("vehicleGroupGlassSummaryColumn.detail"),
		webapp.WithService("VehicleGroupGlassSummaryColumn", "Detail"),
		webapp.WithBinder(webapp.PathValueBinder[string]("code")),
	)

	api.PATCH(
		"/vehicle-group-glass-summary-columns/{code}",
		webapp.WithName("vehicleGroupGlassSummaryColumn.update"),
		webapp.WithPermission("vehicleGroupGlassSummaryColumn.update"),
		webapp.WithService("VehicleGroupGlassSummaryColumn", "Update"),
		webapp.WithBinder(
			webapp.UpdateByPathKeysBinder[
				*models.VehicleGroupGlassSummaryColumnKey,
				*models.VehicleGroupGlassSummaryColumn,
			]("code"),
		),
	)

	api.DELETE(
		"/vehicle-group-glass-summary-columns/{code}",
		webapp.WithName("vehicleGroupGlassSummaryColumn.delete"),
		webapp.WithPermission("vehicleGroupGlassSummaryColumn.delete"),
		webapp.WithService("VehicleGroupGlassSummaryColumn", "Delete"),
		webapp.WithBinder(webapp.PathValueBinder[string]("code")),
	)
}
