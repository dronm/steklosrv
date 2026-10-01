package httpapi

import (
	"fmt"
	"net/http"
	"strconv"
	"strings"
	"time"

	"github.com/dronm/steklomarket/internal/models"
	"github.com/dronm/webapp"
)

func vehicleGroupAGCCarouselRoutes(api *webapp.Group) {
	api.GET(
		"/vehicle-groups/{vehicleGroupID}/photos/carousel",
		webapp.WithName("vehicleGroupAGCCarousel.detail"),
		webapp.WithPermission("vehicleGroup.detail"),
		webapp.WithService("VehicleGroupAGCCarousel", "Detail"),
		webapp.WithBinder(webapp.PathValueBinder[int]("vehicleGroupID")),
	)
	api.POST(
		"/vehicle-groups/{vehicleGroupID}/photos/carousel/import",
		webapp.WithName("vehicleGroupAGCCarousel.import"),
		webapp.WithPermission("vehicleGroup.update"),
		webapp.WithTimeout(240*time.Second),
		webapp.WithService("VehicleGroupAGCCarousel", "Import"),
		webapp.WithBinder(vehicleGroupAGCCarouselImportBinder()),
	)
	api.PATCH(
		"/vehicle-groups/{vehicleGroupID}/photos/carousel/selection",
		webapp.WithName("vehicleGroupAGCCarousel.selection"),
		webapp.WithPermission("vehicleGroup.update"),
		webapp.WithService("VehicleGroupAGCCarousel", "Selection"),
		webapp.WithBinder(vehicleGroupAGCCarouselSelectionBinder()),
	)
	api.PATCH(
		"/vehicle-groups/{vehicleGroupID}/photos/carousel/items",
		webapp.WithName("vehicleGroupAGCCarousel.items"),
		webapp.WithPermission("vehicleGroup.update"),
		webapp.WithService("VehicleGroupAGCCarousel", "Items"),
		webapp.WithBinder(vehicleGroupAGCCarouselItemsBinder()),
	)
	api.PATCH(
		"/vehicle-groups/{vehicleGroupID}/photos/carousel/items/shift-right",
		webapp.WithName("vehicleGroupAGCCarousel.shiftRight"),
		webapp.WithPermission("vehicleGroup.update"),
		webapp.WithService("VehicleGroupAGCCarousel", "ShiftRight"),
		webapp.WithBinder(vehicleGroupAGCCarouselShiftRightBinder()),
	)
	api.POST(
		"/vehicle-groups/{vehicleGroupID}/photos/carousel/items/{itemID}/remove-watermarks",
		webapp.WithName("vehicleGroupAGCCarousel.removeWatermarks"),
		webapp.WithPermission("vehicleGroup.update"),
		webapp.WithTimeout(400*time.Second),
		webapp.WithService("VehicleGroupAGCCarousel", "RemoveWatermarks"),
		webapp.WithBinder(vehicleGroupAGCCarouselImageBinder()),
	)
	api.PATCH(
		"/vehicle-groups/{vehicleGroupID}/photos/carousel/items/{itemID}/restore-original",
		webapp.WithName("vehicleGroupAGCCarousel.restoreOriginal"),
		webapp.WithPermission("vehicleGroup.update"),
		webapp.WithService("VehicleGroupAGCCarousel", "RestoreOriginal"),
		webapp.WithBinder(vehicleGroupAGCCarouselImageBinder()),
	)
	api.PATCH(
		"/vehicle-groups/{vehicleGroupID}/photos/carousel/items/{itemID}/use-cleaned",
		webapp.WithName("vehicleGroupAGCCarousel.useCleaned"),
		webapp.WithPermission("vehicleGroup.update"),
		webapp.WithService("VehicleGroupAGCCarousel", "UseCleaned"),
		webapp.WithBinder(vehicleGroupAGCCarouselImageBinder()),
	)
}

func vehicleGroupAGCCarouselImageBinder() webapp.Binder {
	return func(r *http.Request) (any, error) {
		groupID, err := vehicleGroupIDFromRequest(r)
		if err != nil {
			return nil, err
		}
		itemID, err := strconv.ParseInt(strings.TrimSpace(r.PathValue("itemID")), 10, 64)
		if err != nil || itemID <= 0 {
			return nil, fmt.Errorf("itemID path value must be a positive integer")
		}
		return models.VehicleGroupAGCCarouselImageRequest{VehicleGroupID: groupID, ItemID: itemID}, nil
	}
}

func vehicleGroupAGCCarouselImportBinder() webapp.Binder {
	return func(r *http.Request) (any, error) {
		id, err := vehicleGroupIDFromRequest(r)
		if err != nil {
			return nil, err
		}
		var input models.VehicleGroupAGCCarouselImportRequest
		if err := strictPhotoJSON(r.Body, &input); err != nil {
			return nil, fmt.Errorf("decode AGC carousel import: %w", err)
		}
		input.VehicleGroupID = id
		return input, nil
	}
}

func vehicleGroupAGCCarouselSelectionBinder() webapp.Binder {
	return func(r *http.Request) (any, error) {
		id, err := vehicleGroupIDFromRequest(r)
		if err != nil {
			return nil, err
		}
		var input models.VehicleGroupAGCCarouselSelectionRequest
		if err := strictPhotoJSON(r.Body, &input); err != nil {
			return nil, fmt.Errorf("decode AGC carousel selection: %w", err)
		}
		input.VehicleGroupID = id
		return input, nil
	}
}

func vehicleGroupAGCCarouselItemsBinder() webapp.Binder {
	return func(r *http.Request) (any, error) {
		id, err := vehicleGroupIDFromRequest(r)
		if err != nil {
			return nil, err
		}
		var input models.VehicleGroupAGCCarouselItemsRequest
		if err := strictPhotoJSON(r.Body, &input); err != nil {
			return nil, fmt.Errorf("decode AGC carousel items: %w", err)
		}
		input.VehicleGroupID = id
		return input, nil
	}
}

func vehicleGroupAGCCarouselShiftRightBinder() webapp.Binder {
	return func(r *http.Request) (any, error) {
		id, err := vehicleGroupIDFromRequest(r)
		if err != nil {
			return nil, err
		}
		var input models.VehicleGroupAGCCarouselShiftRightRequest
		if err := strictPhotoJSON(r.Body, &input); err != nil {
			return nil, fmt.Errorf("decode AGC carousel shift: %w", err)
		}
		input.VehicleGroupID = id
		return input, nil
	}
}
