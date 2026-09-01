package httpapi

import (
	"net/http"

	"github.com/dronm/steklomarket/internal/models"
	"github.com/dronm/webapp"
)

func vehicleBrandOriginalNumberFormatRuleRoutes(api *webapp.Group) {
	api.POST("/vehicle-brand-original-number-format-rules",
		webapp.WithName("vehicleBrandOriginalNumberFormatRule.create"),
		webapp.WithPermission("vehicleBrandOriginalNumberFormatRule.create"),
		webapp.WithService("VehicleBrandOriginalNumberFormatRule", "Create"),
		webapp.WithBinder(webapp.InsertInputBinder[*models.VehicleBrandOriginalNumberFormatRule]()),
		webapp.WithSuccessCode(http.StatusCreated),
	)
	api.GET("/vehicle-brand-original-number-format-rules",
		webapp.WithName("vehicleBrandOriginalNumberFormatRule.list"),
		webapp.WithPermission("vehicleBrandOriginalNumberFormatRule.list"),
		webapp.WithService("VehicleBrandOriginalNumberFormatRule", "List"),
		webapp.WithBinder(webapp.CollectionParamsBinder()),
	)
	api.GET("/vehicle-brand-original-number-format-rules/{id}",
		webapp.WithName("vehicleBrandOriginalNumberFormatRule.detail"),
		webapp.WithPermission("vehicleBrandOriginalNumberFormatRule.detail"),
		webapp.WithService("VehicleBrandOriginalNumberFormatRule", "Detail"),
		webapp.WithBinder(webapp.PathValueBinder[int]("id")),
	)
	api.PATCH("/vehicle-brand-original-number-format-rules/{id}",
		webapp.WithName("vehicleBrandOriginalNumberFormatRule.update"),
		webapp.WithPermission("vehicleBrandOriginalNumberFormatRule.update"),
		webapp.WithService("VehicleBrandOriginalNumberFormatRule", "Update"),
		webapp.WithBinder(webapp.UpdateByPathKeysBinder[*models.VehicleBrandOriginalNumberFormatRuleKey, *models.VehicleBrandOriginalNumberFormatRule]("id")),
	)
	api.DELETE("/vehicle-brand-original-number-format-rules/{id}",
		webapp.WithName("vehicleBrandOriginalNumberFormatRule.delete"),
		webapp.WithPermission("vehicleBrandOriginalNumberFormatRule.delete"),
		webapp.WithService("VehicleBrandOriginalNumberFormatRule", "Delete"),
		webapp.WithBinder(webapp.PathValueBinder[int]("id")),
	)
}
