package httpapi

import (
	"fmt"
	"net/http"

	"github.com/dronm/modelbind"
	"github.com/dronm/steklomarket/internal/models"
	"github.com/dronm/webapp"
)

func catalogueItemRoutes(api *webapp.Group) {
	api.POST(
		"/catalogue-items",
		webapp.WithName("catalogueItem.create"),
		webapp.WithPermission("catalogueItem.create"),
		webapp.WithService("CatalogueItem", "Create"),
		webapp.WithBinder(webapp.InsertInputBinder[*models.CatalogueItem]()),
		webapp.WithSuccessCode(http.StatusCreated),
	)

	api.GET(
		"/catalogue-items",
		webapp.WithName("catalogueItem.list"),
		webapp.WithPermission("catalogueItem.list"),
		webapp.WithService("CatalogueItem", "List"),
		webapp.WithBinder(webapp.CollectionParamsBinder()),
	)

	api.GET(
		"/catalogue-items/{groupCode}/{itemCode}",
		webapp.WithName("catalogueItem.detail"),
		webapp.WithPermission("catalogueItem.detail"),
		webapp.WithService("CatalogueItem", "Detail"),
		webapp.WithBinder(catalogueItemKeyBinder()),
	)

	api.PATCH(
		"/catalogue-items/{groupCode}/{itemCode}",
		webapp.WithName("catalogueItem.update"),
		webapp.WithPermission("catalogueItem.update"),
		webapp.WithService("CatalogueItem", "Update"),
		webapp.WithBinder(catalogueItemUpdateBinder()),
	)

	api.DELETE(
		"/catalogue-items/{groupCode}/{itemCode}",
		webapp.WithName("catalogueItem.delete"),
		webapp.WithPermission("catalogueItem.delete"),
		webapp.WithService("CatalogueItem", "Delete"),
		webapp.WithBinder(catalogueItemKeyBinder()),
	)
}

func catalogueItemKeyBinder() webapp.Binder {
	return func(r *http.Request) (any, error) {
		return catalogueItemKeyFromRequest(r)
	}
}

func catalogueItemUpdateBinder() webapp.Binder {
	return func(r *http.Request) (any, error) {
		key, err := catalogueItemKeyFromRequest(r)
		if err != nil {
			return nil, err
		}

		bodyInput, err := modelbind.DecodeRequestInput[*models.CatalogueItem](r)
		if err != nil {
			return nil, fmt.Errorf("decode catalogue item update request: %w", err)
		}

		if err := bodyInput.Validate(false); err != nil {
			return nil, fmt.Errorf("validate catalogue item update request: %w", err)
		}

		return webapp.UpdateByKeysInput[*models.CatalogueItemKey, *models.CatalogueItem]{
			Keys:  &key,
			Input: bodyInput,
		}, nil
	}
}

func catalogueItemKeyFromRequest(r *http.Request) (models.CatalogueItemKey, error) {
	key := models.CatalogueItemKey{
		GroupCode: r.PathValue("groupCode"),
		ItemCode:  r.PathValue("itemCode"),
	}

	if key.GroupCode == "" {
		return models.CatalogueItemKey{}, fmt.Errorf("catalogue item groupCode path value is required")
	}
	if key.ItemCode == "" {
		return models.CatalogueItemKey{}, fmt.Errorf("catalogue item itemCode path value is required")
	}

	return key, nil
}
