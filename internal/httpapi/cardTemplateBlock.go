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

func cardTemplateBlockRoutes(api *webapp.Group) {
	api.POST(
		"/card-template-blocks",
		webapp.WithName("cardTemplateBlock.create"),
		webapp.WithPermission("cardTemplateBlock.create"),
		webapp.WithService("CardTemplateBlock", "Create"),
		webapp.WithBinder(webapp.InsertInputBinder[*models.CardTemplateBlock]()),
		webapp.WithSuccessCode(http.StatusCreated),
	)

	api.GET(
		"/card-template-blocks",
		webapp.WithName("cardTemplateBlock.list"),
		webapp.WithPermission("cardTemplateBlock.list"),
		webapp.WithService("CardTemplateBlock", "List"),
		webapp.WithBinder(webapp.CollectionParamsBinder()),
	)

	api.GET(
		"/card-template-blocks/{cardTemplateID}/{cardBlockID}",
		webapp.WithName("cardTemplateBlock.detail"),
		webapp.WithPermission("cardTemplateBlock.detail"),
		webapp.WithService("CardTemplateBlock", "Detail"),
		webapp.WithBinder(cardTemplateBlockKeyBinder()),
	)

	api.PATCH(
		"/card-template-blocks/{cardTemplateID}/{cardBlockID}",
		webapp.WithName("cardTemplateBlock.update"),
		webapp.WithPermission("cardTemplateBlock.update"),
		webapp.WithService("CardTemplateBlock", "Update"),
		webapp.WithBinder(cardTemplateBlockUpdateBinder()),
	)

	api.DELETE(
		"/card-template-blocks/{cardTemplateID}/{cardBlockID}",
		webapp.WithName("cardTemplateBlock.delete"),
		webapp.WithPermission("cardTemplateBlock.delete"),
		webapp.WithService("CardTemplateBlock", "Delete"),
		webapp.WithBinder(cardTemplateBlockKeyBinder()),
	)
}

func cardTemplateBlockKeyBinder() webapp.Binder {
	return func(r *http.Request) (any, error) {
		return cardTemplateBlockKeyFromRequest(r)
	}
}

func cardTemplateBlockUpdateBinder() webapp.Binder {
	return func(r *http.Request) (any, error) {
		key, err := cardTemplateBlockKeyFromRequest(r)
		if err != nil {
			return nil, err
		}

		bodyInput, err := modelbind.DecodeRequestInput[*models.CardTemplateBlock](r)
		if err != nil {
			return nil, fmt.Errorf("decode card template block update request: %w", err)
		}
		if err := bodyInput.Validate(false); err != nil {
			return nil, fmt.Errorf("validate card template block update request: %w", err)
		}

		return webapp.UpdateByKeysInput[*models.CardTemplateBlockKey, *models.CardTemplateBlock]{
			Keys:  &key,
			Input: bodyInput,
		}, nil
	}
}

func cardTemplateBlockKeyFromRequest(r *http.Request) (models.CardTemplateBlockKey, error) {
	cardTemplateID, err := strconv.Atoi(strings.TrimSpace(r.PathValue("cardTemplateID")))
	if err != nil || cardTemplateID <= 0 {
		return models.CardTemplateBlockKey{}, fmt.Errorf(
			"card template id path value should be a positive integer",
		)
	}

	cardBlockID, err := strconv.Atoi(strings.TrimSpace(r.PathValue("cardBlockID")))
	if err != nil || cardBlockID <= 0 {
		return models.CardTemplateBlockKey{}, fmt.Errorf(
			"card block id path value should be a positive integer",
		)
	}

	return models.CardTemplateBlockKey{
		CardTemplateID: cardTemplateID,
		CardBlockID:    cardBlockID,
	}, nil
}
