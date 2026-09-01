package httpapi

import (
	"net/http"

	"github.com/dronm/steklomarket/internal/models"
	"github.com/dronm/webapp"
)

func cameraCalibrationResolutionRuleRoutes(api *webapp.Group) {
	api.POST(
		"/camera-calibration-resolution-rules",
		webapp.WithName("cameraCalibrationResolutionRule.create"),
		webapp.WithPermission("cameraCalibrationResolutionRule.create"),
		webapp.WithService("CameraCalibrationResolutionRule", "Create"),
		webapp.WithBinder(webapp.InsertInputBinder[*models.CameraCalibrationResolutionRule]()),
		webapp.WithSuccessCode(http.StatusCreated),
	)

	api.GET(
		"/camera-calibration-resolution-rules",
		webapp.WithName("cameraCalibrationResolutionRule.list"),
		webapp.WithPermission("cameraCalibrationResolutionRule.list"),
		webapp.WithService("CameraCalibrationResolutionRule", "List"),
		webapp.WithBinder(webapp.CollectionParamsBinder()),
	)

	api.GET(
		"/camera-calibration-resolution-rules/{id}",
		webapp.WithName("cameraCalibrationResolutionRule.detail"),
		webapp.WithPermission("cameraCalibrationResolutionRule.detail"),
		webapp.WithService("CameraCalibrationResolutionRule", "Detail"),
		webapp.WithBinder(webapp.PathValueBinder[int]("id")),
	)

	api.PATCH(
		"/camera-calibration-resolution-rules/{id}",
		webapp.WithName("cameraCalibrationResolutionRule.update"),
		webapp.WithPermission("cameraCalibrationResolutionRule.update"),
		webapp.WithService("CameraCalibrationResolutionRule", "Update"),
		webapp.WithBinder(webapp.UpdateByPathKeysBinder[*models.CameraCalibrationResolutionRuleKey, *models.CameraCalibrationResolutionRule]("id")),
	)

	api.DELETE(
		"/camera-calibration-resolution-rules/{id}",
		webapp.WithName("cameraCalibrationResolutionRule.delete"),
		webapp.WithPermission("cameraCalibrationResolutionRule.delete"),
		webapp.WithService("CameraCalibrationResolutionRule", "Delete"),
		webapp.WithBinder(webapp.PathValueBinder[int]("id")),
	)
}
