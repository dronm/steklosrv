package httpapi

import (
	"encoding/json"
	"fmt"
	"net/http"
	"strconv"

	"github.com/dronm/modelbind"
	"github.com/dronm/steklomarket/internal/models"
	"github.com/dronm/webapp"
)

func vehicleGroupGlassRoutes(api *webapp.Group) {
	api.GET(
		"/vehicle-groups/{vehicleGroupID}/glasses/context",
		webapp.WithName("vehicleGroupGlass.context"),
		webapp.WithPermission("vehicleGroupGlass.context"),
		webapp.WithService("VehicleGroupGlass", "Context"),
		webapp.WithBinder(webapp.PathValueBinder[int]("vehicleGroupID")),
	)

	api.GET(
		"/vehicle-groups/{vehicleGroupID}/glasses/products",
		webapp.WithName("vehicleGroupGlass.productList"),
		webapp.WithPermission("vehicleGroupGlass.productList"),
		webapp.WithService("VehicleGroupGlass", "ProductList"),
		webapp.WithBinder(vehicleGroupGlassProductListBinder()),
	)

	api.GET(
		"/vehicle-groups/{vehicleGroupID}/glasses/variants/{vehicleGroupVariantID}/summary",
		webapp.WithName("vehicleGroupGlass.summary"),
		webapp.WithPermission("vehicleGroupGlass.summary"),
		webapp.WithService("VehicleGroupGlass", "Summary"),
		webapp.WithBinder(vehicleGroupGlassVariantSummaryBinder()),
	)

	api.PATCH(
		"/vehicle-groups/{vehicleGroupID}/glasses/variants/{vehicleGroupVariantID}/summary-annotations",
		webapp.WithName("vehicleGroupGlass.summaryAnnotations"),
		webapp.WithPermission("vehicleGroupGlass.summaryAnnotations"),
		webapp.WithService("VehicleGroupGlass", "SaveSummaryAnnotations"),
		webapp.WithBinder(vehicleGroupGlassSummaryAnnotationsBinder()),
	)

	api.DELETE(
		"/vehicle-groups/{vehicleGroupID}/glasses/variants/{vehicleGroupVariantID}/summary/classes/{productClassCode}",
		webapp.WithName("vehicleGroupGlass.removeSummaryClass"),
		webapp.WithPermission("vehicleGroupGlass.removeSummaryClass"),
		webapp.WithService("VehicleGroupGlass", "RemoveSummaryClass"),
		webapp.WithBinder(vehicleGroupGlassRemoveSummaryClassBinder()),
	)

	api.POST(
		"/vehicle-groups/{vehicleGroupID}/glasses/distribute",
		webapp.WithName("vehicleGroupGlass.distribute"),
		webapp.WithPermission("vehicleGroupGlass.distribute"),
		webapp.WithService("VehicleGroupGlass", "Distribute"),
		webapp.WithBinder(vehicleGroupGlassDistributeBinder()),
		webapp.WithSuccessCode(http.StatusCreated),
	)
}

func vehicleGroupGlassProductListBinder() webapp.Binder {
	return func(r *http.Request) (any, error) {
		vehicleGroupID, err := vehicleGroupIDFromRequest(r)
		if err != nil {
			return nil, err
		}

		paramsRaw, err := webapp.CollectionParamsBinder()(r)
		if err != nil {
			return nil, fmt.Errorf("decode vehicle group glass product collection params: %w", err)
		}
		params, ok := paramsRaw.(modelbind.CollectionParams)
		if !ok {
			return nil, fmt.Errorf("unexpected collection params type %T", paramsRaw)
		}

		return models.VehicleGroupGlassProductListInput{
			VehicleGroupID: vehicleGroupID,
			Params:         params,
		}, nil
	}
}

func vehicleGroupGlassDistributeBinder() webapp.Binder {
	return func(r *http.Request) (any, error) {
		vehicleGroupID, err := vehicleGroupIDFromRequest(r)
		if err != nil {
			return nil, err
		}

		var input models.VehicleGroupProductDistributeInput
		decoder := json.NewDecoder(r.Body)
		decoder.DisallowUnknownFields()
		if err := decoder.Decode(&input); err != nil {
			return nil, fmt.Errorf("decode vehicle group product distribution request: %w", err)
		}

		return models.VehicleGroupProductDistributeRequest{
			VehicleGroupID: vehicleGroupID,
			Input:          input,
		}, nil
	}
}

func vehicleGroupIDFromRequest(r *http.Request) (int, error) {
	value := r.PathValue("vehicleGroupID")
	vehicleGroupID, err := strconv.Atoi(value)
	if err != nil || vehicleGroupID <= 0 {
		return 0, fmt.Errorf("invalid vehicleGroupID path value %q", value)
	}
	return vehicleGroupID, nil
}

func vehicleGroupGlassVariantSummaryBinder() webapp.Binder {
	return func(r *http.Request) (any, error) {
		vehicleGroupID, err := vehicleGroupIDFromRequest(r)
		if err != nil {
			return nil, err
		}
		variantID, err := positivePathInt(r, "vehicleGroupVariantID")
		if err != nil {
			return nil, err
		}

		return models.VehicleGroupGlassVariantSummaryRequest{
			VehicleGroupID:        vehicleGroupID,
			VehicleGroupVariantID: variantID,
		}, nil
	}
}

func vehicleGroupGlassSummaryAnnotationsBinder() webapp.Binder {
	return func(r *http.Request) (any, error) {
		requestRaw, err := vehicleGroupGlassVariantSummaryBinder()(r)
		if err != nil {
			return nil, err
		}
		request, ok := requestRaw.(models.VehicleGroupGlassVariantSummaryRequest)
		if !ok {
			return nil, fmt.Errorf("unexpected subgroup summary request type %T", requestRaw)
		}

		var input models.VehicleGroupGlassSummaryAnnotationsInput
		decoder := json.NewDecoder(r.Body)
		decoder.DisallowUnknownFields()
		if err := decoder.Decode(&input); err != nil {
			return nil, fmt.Errorf("decode subgroup summary annotations: %w", err)
		}

		return models.VehicleGroupGlassSummaryAnnotationsRequest{
			VehicleGroupID:        request.VehicleGroupID,
			VehicleGroupVariantID: request.VehicleGroupVariantID,
			Input:                 input,
		}, nil
	}
}

func vehicleGroupGlassRemoveSummaryClassBinder() webapp.Binder {
	return func(r *http.Request) (any, error) {
		requestRaw, err := vehicleGroupGlassVariantSummaryBinder()(r)
		if err != nil {
			return nil, err
		}
		request, ok := requestRaw.(models.VehicleGroupGlassVariantSummaryRequest)
		if !ok {
			return nil, fmt.Errorf("unexpected subgroup summary request type %T", requestRaw)
		}

		productClassCode := r.PathValue("productClassCode")
		if productClassCode == "" {
			return nil, fmt.Errorf("productClassCode path value is required")
		}

		return models.VehicleGroupGlassRemoveSummaryClassRequest{
			VehicleGroupID:        request.VehicleGroupID,
			VehicleGroupVariantID: request.VehicleGroupVariantID,
			ProductClassCode:      productClassCode,
		}, nil
	}
}
