package httpapi

import (
	"fmt"
	"net/http"
	"strconv"
	"strings"

	"github.com/dronm/modelbind"
	"github.com/dronm/steklomarket/internal/models"
	"github.com/dronm/webapp"
)

func mediaSetItemRoutes(api *webapp.Group) {
	api.POST(
		"/media-set-items",
		webapp.WithName("mediaSetItem.create"),
		webapp.WithPermission("mediaSetItem.create"),
		webapp.WithService("MediaSetItem", "Create"),
		webapp.WithBinder(webapp.InsertInputBinder[*models.MediaSetItem]()),
		webapp.WithSuccessCode(http.StatusCreated),
	)

	api.GET(
		"/media-set-items",
		webapp.WithName("mediaSetItem.list"),
		webapp.WithPermission("mediaSetItem.list"),
		webapp.WithService("MediaSetItem", "List"),
		webapp.WithBinder(webapp.CollectionParamsBinder()),
	)

	api.GET(
		"/media-set-items/{mediaSetID}/{mediaAssetID}",
		webapp.WithName("mediaSetItem.detail"),
		webapp.WithPermission("mediaSetItem.detail"),
		webapp.WithService("MediaSetItem", "Detail"),
		webapp.WithBinder(mediaSetItemKeyBinder()),
	)

	api.PATCH(
		"/media-set-items/{mediaSetID}/{mediaAssetID}",
		webapp.WithName("mediaSetItem.update"),
		webapp.WithPermission("mediaSetItem.update"),
		webapp.WithService("MediaSetItem", "Update"),
		webapp.WithBinder(mediaSetItemUpdateBinder()),
	)

	api.DELETE(
		"/media-set-items/{mediaSetID}/{mediaAssetID}",
		webapp.WithName("mediaSetItem.delete"),
		webapp.WithPermission("mediaSetItem.delete"),
		webapp.WithService("MediaSetItem", "Delete"),
		webapp.WithBinder(mediaSetItemKeyBinder()),
	)
}

func mediaSetItemKeyBinder() webapp.Binder {
	return func(r *http.Request) (any, error) {
		return mediaSetItemKeyFromRequest(r)
	}
}

func mediaSetItemUpdateBinder() webapp.Binder {
	return func(r *http.Request) (any, error) {
		key, err := mediaSetItemKeyFromRequest(r)
		if err != nil {
			return nil, err
		}

		bodyInput, err := modelbind.DecodeRequestInput[*models.MediaSetItem](r)
		if err != nil {
			return nil, fmt.Errorf("decode media set item update request: %w", err)
		}
		if err := bodyInput.Validate(false); err != nil {
			return nil, fmt.Errorf("validate media set item update request: %w", err)
		}

		return webapp.UpdateByKeysInput[*models.MediaSetItemKey, *models.MediaSetItem]{
			Keys:  &key,
			Input: bodyInput,
		}, nil
	}
}

func mediaSetItemKeyFromRequest(r *http.Request) (models.MediaSetItemKey, error) {
	mediaSetID, err := strconv.Atoi(strings.TrimSpace(r.PathValue("mediaSetID")))
	if err != nil || mediaSetID <= 0 {
		return models.MediaSetItemKey{}, fmt.Errorf("media set id path value should be a positive integer")
	}

	mediaAssetID := strings.TrimSpace(r.PathValue("mediaAssetID"))
	if mediaAssetID == "" {
		return models.MediaSetItemKey{}, fmt.Errorf("media asset id path value is required")
	}

	return models.MediaSetItemKey{
		MediaSetID:   mediaSetID,
		MediaAssetID: mediaAssetID,
	}, nil
}
