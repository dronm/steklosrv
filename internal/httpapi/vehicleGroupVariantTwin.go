package httpapi

import (
	"fmt"
	"net/http"
	"strconv"

	"github.com/dronm/modelbind"
	"github.com/dronm/steklomarket/internal/models"
	"github.com/dronm/webapp"
)

func vehicleGroupVariantTwinRoutes(api *webapp.Group) {
	api.POST(
		"/vehicle-group-variant-twins",
		webapp.WithName("vehicleGroupVariantTwin.create"),
		webapp.WithPermission("vehicleGroupVariantTwin.create"),
		webapp.WithService("VehicleGroupVariantTwin", "Create"),
		webapp.WithBinder(webapp.InsertInputBinder[*models.VehicleGroupVariantTwin]()),
		webapp.WithSuccessCode(http.StatusCreated),
	)

	api.GET(
		"/vehicle-group-variant-twins",
		webapp.WithName("vehicleGroupVariantTwin.list"),
		webapp.WithPermission("vehicleGroupVariantTwin.list"),
		webapp.WithService("VehicleGroupVariantTwin", "List"),
		webapp.WithBinder(webapp.CollectionParamsBinder()),
	)

	api.GET(
		"/vehicle-group-variant-twins/{variantIDA}/{variantIDB}",
		webapp.WithName("vehicleGroupVariantTwin.detail"),
		webapp.WithPermission("vehicleGroupVariantTwin.detail"),
		webapp.WithService("VehicleGroupVariantTwin", "Detail"),
		webapp.WithBinder(vehicleGroupVariantTwinKeyBinder()),
	)

	api.PATCH(
		"/vehicle-group-variant-twins/{variantIDA}/{variantIDB}",
		webapp.WithName("vehicleGroupVariantTwin.update"),
		webapp.WithPermission("vehicleGroupVariantTwin.update"),
		webapp.WithService("VehicleGroupVariantTwin", "Update"),
		webapp.WithBinder(vehicleGroupVariantTwinUpdateBinder()),
	)

	api.DELETE(
		"/vehicle-group-variant-twins/{variantIDA}/{variantIDB}",
		webapp.WithName("vehicleGroupVariantTwin.delete"),
		webapp.WithPermission("vehicleGroupVariantTwin.delete"),
		webapp.WithService("VehicleGroupVariantTwin", "Delete"),
		webapp.WithBinder(vehicleGroupVariantTwinKeyBinder()),
	)
}

func vehicleGroupVariantTwinKeyBinder() webapp.Binder {
	return func(r *http.Request) (any, error) {
		return vehicleGroupVariantTwinKeyFromRequest(r)
	}
}

func vehicleGroupVariantTwinUpdateBinder() webapp.Binder {
	return func(r *http.Request) (any, error) {
		key, err := vehicleGroupVariantTwinKeyFromRequest(r)
		if err != nil {
			return nil, err
		}

		bodyInput, err := modelbind.DecodeRequestInput[*models.VehicleGroupVariantTwin](r)
		if err != nil {
			return nil, fmt.Errorf("decode vehicle group variant twin update request: %w", err)
		}

		if err := bodyInput.Validate(false); err != nil {
			return nil, fmt.Errorf("validate vehicle group variant twin update request: %w", err)
		}

		return webapp.UpdateByKeysInput[*models.VehicleGroupVariantTwinKey, *models.VehicleGroupVariantTwin]{
			Keys:  &key,
			Input: bodyInput,
		}, nil
	}
}

func vehicleGroupVariantTwinKeyFromRequest(r *http.Request) (models.VehicleGroupVariantTwinKey, error) {
	variantIDA, err := strconv.Atoi(r.PathValue("variantIDA"))
	if err != nil {
		return models.VehicleGroupVariantTwinKey{}, fmt.Errorf("vehicle group variant twin variantIDA path value is invalid: %w", err)
	}

	variantIDB, err := strconv.Atoi(r.PathValue("variantIDB"))
	if err != nil {
		return models.VehicleGroupVariantTwinKey{}, fmt.Errorf("vehicle group variant twin variantIDB path value is invalid: %w", err)
	}
	if variantIDA > variantIDB {
		variantIDA, variantIDB = variantIDB, variantIDA
	}

	return models.VehicleGroupVariantTwinKey{
		VariantIDA: variantIDA,
		VariantIDB: variantIDB,
	}, nil
}
