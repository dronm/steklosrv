package httpapi

import (
	"net/http"
	"strings"
	"time"

	"github.com/dronm/steklomarket/internal/services"
	"github.com/dronm/webapp"
)

func vehicleGroupCommonPhotoRoutes(api *webapp.Group) {
	api.GET("/vehicle-groups/{vehicleGroupID}/photos/common",
		webapp.WithName("vehicleGroupPhoto.common"), webapp.WithPermission("vehicleGroup.detail"),
		webapp.WithService("VehicleGroupPhoto", "Common"), webapp.WithBinder(vehicleGroupCommonPhotoScopeBinder))
	api.POST("/vehicle-groups/{vehicleGroupID}/photos/common/{slot}/process",
		webapp.WithName("vehicleGroupPhoto.commonProcess"), webapp.WithPermission("vehicleGroup.update"),
		webapp.WithTimeout(400*time.Second), webapp.WithService("VehicleGroupPhoto", "CommonProcess"), webapp.WithBinder(vehicleGroupCommonPhotoBinder(true)))
	api.DELETE("/vehicle-groups/{vehicleGroupID}/photos/common/{slot}",
		webapp.WithName("vehicleGroupPhoto.commonDelete"), webapp.WithPermission("vehicleGroup.update"),
		webapp.WithService("VehicleGroupPhoto", "CommonDelete"), webapp.WithBinder(vehicleGroupCommonPhotoBinder(false)))
}

func vehicleGroupCommonPhotoScopeBinder(r *http.Request) (any, error) {
	groupID, err := vehicleGroupIDFromRequest(r)
	if err != nil {
		return nil, err
	}
	kind := strings.TrimSpace(r.URL.Query().Get("glass_kind"))
	if kind != "" {
		if err := services.ValidatePhotoGlassKind(kind); err != nil {
			return nil, err
		}
	}
	return services.VehicleGroupPhotoScopeInput{GroupID: groupID, GlassKind: kind}, nil
}

func vehicleGroupCommonPhotoBinder(process bool) webapp.Binder {
	return func(r *http.Request) (any, error) {
		groupID, err := vehicleGroupIDFromRequest(r)
		if err != nil {
			return nil, err
		}
		slot := r.PathValue("slot")
		switch slot {
		case "options_external", "glass_inside", "options_inside", "equipment_collage_1", "equipment_collage_2", "equipment_1", "equipment_2", "equipment_3", "equipment_4", "equipment_5", "equipment_6", "equipment_7", "equipment_8", "equipment_9", "equipment_10", "brand_properties":
		default:
			return nil, webapp.BadRequest("unknown common photo slot", nil)
		}
		input := services.VehicleGroupEditablePhotoInput{GroupID: groupID, Slot: slot}
		if !process {
			input.GlassKind, err = glassKindFromRequest(r)
			if err != nil {
				return nil, err
			}
			return input, nil
		}
		if strings.HasPrefix(slot, "equipment_collage_") {
			return equipmentCollageMultipart(r, input)
		}
		return editablePhotoMultipart(r, input, false)
	}
}
