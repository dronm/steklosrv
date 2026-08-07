package httpapi

import (
	"encoding/json"
	"fmt"
	"net/http"
	"strconv"

	"github.com/dronm/steklomarket/internal/models"
	"github.com/dronm/webapp"
)

func productFeatureParameterRoutes(api *webapp.Group) {
	api.GET(
		"/products/{productID}/feature-parameters",
		webapp.WithName("productFeatureParameter.list"),
		webapp.WithPermission("productFeatureParameter.list"),
		webapp.WithService("ProductFeatureParameter", "List"),
		webapp.WithBinder(webapp.PathValueBinder[int]("productID")),
	)
	api.PATCH(
		"/products/{productID}/feature-parameters/{parameterCode}",
		webapp.WithName("productFeatureParameter.update"),
		webapp.WithPermission("productFeatureParameter.update"),
		webapp.WithService("ProductFeatureParameter", "Set"),
		webapp.WithBinder(productFeatureParameterSetBinder()),
	)
	api.DELETE(
		"/products/{productID}/feature-parameters/{parameterCode}",
		webapp.WithName("productFeatureParameter.reset"),
		webapp.WithPermission("productFeatureParameter.reset"),
		webapp.WithService("ProductFeatureParameter", "Reset"),
		webapp.WithBinder(productFeatureParameterResetBinder()),
	)

	api.GET(
		"/product-feature-parameter-values",
		webapp.WithName("productFeatureParameterValue.list"),
		webapp.WithPermission("productFeatureParameterValue.list"),
		webapp.WithService("ProductFeatureParameter", "ValueList"),
		webapp.WithBinder(webapp.CollectionParamsBinder()),
	)
	api.GET(
		"/product-feature-parameter-values/{id}",
		webapp.WithName("productFeatureParameterValue.detail"),
		webapp.WithPermission("productFeatureParameterValue.detail"),
		webapp.WithService("ProductFeatureParameter", "ValueDetail"),
		webapp.WithBinder(webapp.PathValueBinder[int]("id")),
	)

	api.GET(
		"/product-feature-parameter-overrides",
		webapp.WithName("productFeatureParameterOverride.list"),
		webapp.WithPermission("productFeatureParameterOverride.list"),
		webapp.WithService("ProductFeatureParameterOverride", "List"),
		webapp.WithBinder(webapp.CollectionParamsBinder()),
	)
	api.GET(
		"/product-feature-parameter-overrides/{id}",
		webapp.WithName("productFeatureParameterOverride.detail"),
		webapp.WithPermission("productFeatureParameterOverride.detail"),
		webapp.WithService("ProductFeatureParameterOverride", "Detail"),
		webapp.WithBinder(webapp.PathValueBinder[int]("id")),
	)
}

func productFeatureParameterSetBinder() webapp.Binder {
	return func(r *http.Request) (any, error) {
		productID, err := positivePathInt(r, "productID")
		if err != nil {
			return nil, err
		}
		parameterCode := r.PathValue("parameterCode")
		if parameterCode == "" {
			return nil, fmt.Errorf("parameterCode path value is required")
		}
		input := models.ProductFeatureParameterSetInput{}
		decoder := json.NewDecoder(r.Body)
		decoder.DisallowUnknownFields()
		if err := decoder.Decode(&input); err != nil {
			return nil, fmt.Errorf("decode product feature parameter request: %w", err)
		}
		return models.ProductFeatureParameterSetRequest{
			ProductID:     productID,
			ParameterCode: parameterCode,
			Input:         input,
		}, nil
	}
}

func productFeatureParameterResetBinder() webapp.Binder {
	return func(r *http.Request) (any, error) {
		productID, err := positivePathInt(r, "productID")
		if err != nil {
			return nil, err
		}
		parameterCode := r.PathValue("parameterCode")
		if parameterCode == "" {
			return nil, fmt.Errorf("parameterCode path value is required")
		}
		return models.ProductFeatureParameterResetRequest{
			ProductID:     productID,
			ParameterCode: parameterCode,
		}, nil
	}
}

func positivePathInt(r *http.Request, name string) (int, error) {
	value := r.PathValue(name)
	result, err := strconv.Atoi(value)
	if err != nil || result <= 0 {
		return 0, fmt.Errorf("invalid %s path value %q", name, value)
	}
	return result, nil
}
