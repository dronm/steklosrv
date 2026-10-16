package httpapi

import (
	"net/http"

	"github.com/dronm/steklomarket/internal/models"
	"github.com/dronm/webapp"
)

func workScheduleRoutes(api *webapp.Group) {
	api.POST(
		"/work-schedules",
		webapp.WithName("workSchedule.create"),
		webapp.WithPermission("workSchedule.create"),
		webapp.WithService("WorkSchedule", "Create"),
		webapp.WithBinder(webapp.InsertInputBinder[*models.WorkSchedule]()),
		webapp.WithSuccessCode(http.StatusCreated),
	)
	api.GET(
		"/work-schedules",
		webapp.WithName("workSchedule.list"),
		webapp.WithPermission("workSchedule.list"),
		webapp.WithService("WorkSchedule", "List"),
		webapp.WithBinder(webapp.CollectionParamsBinder()),
	)
	api.GET(
		"/work-schedules/{id}",
		webapp.WithName("workSchedule.detail"),
		webapp.WithPermission("workSchedule.detail"),
		webapp.WithService("WorkSchedule", "Detail"),
		webapp.WithBinder(webapp.PathValueBinder[int]("id")),
	)
	api.PATCH(
		"/work-schedules/{id}",
		webapp.WithName("workSchedule.update"),
		webapp.WithPermission("workSchedule.update"),
		webapp.WithService("WorkSchedule", "Update"),
		webapp.WithBinder(webapp.UpdateByPathKeysBinder[*models.WorkScheduleKey, *models.WorkSchedule]("id")),
	)
	api.DELETE(
		"/work-schedules/{id}",
		webapp.WithName("workSchedule.delete"),
		webapp.WithPermission("workSchedule.delete"),
		webapp.WithService("WorkSchedule", "Delete"),
		webapp.WithBinder(webapp.PathValueBinder[int]("id")),
	)
}
