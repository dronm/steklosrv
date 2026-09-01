package services

import (
	"context"
	"errors"
	"fmt"
	"regexp"
	"strings"

	"github.com/dronm/ds/v4"
	"github.com/dronm/modelbind"
	"github.com/dronm/modelbind/types"
	"github.com/dronm/session"
	"github.com/dronm/steklomarket/internal/apperrors"
	"github.com/dronm/steklomarket/internal/models"
	"github.com/dronm/webapp"
	wmodels "github.com/dronm/webapp/models"
)

var cardConfigurationCodePattern = regexp.MustCompile(`^[a-z][a-z0-9_]*$`)

type CardTemplateService struct {
	DB      ds.Provider
	Session session.Session
	QueryID string
}

func NewCardTemplateService(ctx webapp.ServiceContext) any {
	return &CardTemplateService{
		DB:      ctx.DB,
		Session: ctx.Session,
		QueryID: ctx.QueryID,
	}
}

func RegisterCardTemplateService() {
	webapp.MustRegisterService(
		"CardTemplate",
		&CardTemplateService{},
		NewCardTemplateService,
		webapp.WithCRUDNotifications(),
	)
}

func (s *CardTemplateService) Create(
	ctx context.Context,
	input modelbind.ModelInput[*models.CardTemplate],
) (map[string]any, error) {
	if err := s.requireReady(); err != nil {
		return nil, err
	}
	if input.Model == nil {
		return nil, webapp.BadRequest("card template input is required", nil)
	}
	if err := normalizeAndValidateCardTemplate(input.Model); err != nil {
		return nil, err
	}

	result, err := webapp.InsertModelInput(ctx, s.DB, input, nil)
	if err != nil {
		return nil, fmt.Errorf("insert card template: %w", err)
	}

	return result, nil
}

func (s *CardTemplateService) Update(
	ctx context.Context,
	input webapp.UpdateByKeysInput[*models.CardTemplateKey, *models.CardTemplate],
) (wmodels.RowsAffectedResponse, error) {
	if err := s.requireReady(); err != nil {
		return wmodels.RowsAffectedResponse{}, err
	}
	if input.Keys == nil || input.Keys.ID <= 0 {
		return wmodels.RowsAffectedResponse{}, webapp.BadRequest("card template id is required", nil)
	}
	if input.Input.Model == nil {
		return wmodels.RowsAffectedResponse{}, webapp.BadRequest("card template input is required", nil)
	}
	if err := normalizeAndValidateCardTemplateUpdate(&input.Input); err != nil {
		return wmodels.RowsAffectedResponse{}, err
	}

	rowsAffected, err := webapp.UpdateModelInput(ctx, s.DB, input.Keys, input.Input, nil)
	if err != nil {
		return wmodels.RowsAffectedResponse{}, fmt.Errorf("update card template %d: %w", input.Keys.ID, err)
	}
	if rowsAffected == 0 {
		return wmodels.RowsAffectedResponse{}, webapp.NotFound(
			"card template not found",
			map[string]any{"id": input.Keys.ID},
		)
	}

	return wmodels.RowsAffectedResponse{RowsAffected: rowsAffected}, nil
}

func (s *CardTemplateService) Delete(
	ctx context.Context,
	id int,
) (wmodels.RowsAffectedResponse, error) {
	if err := s.requireReady(); err != nil {
		return wmodels.RowsAffectedResponse{}, err
	}
	if id <= 0 {
		return wmodels.RowsAffectedResponse{}, webapp.BadRequest("card template id is required", nil)
	}

	rowsAffected, err := webapp.DeleteModel(
		ctx,
		s.DB,
		[]types.DBModel{models.CardTemplateKey{ID: id}},
		nil,
	)
	if err != nil {
		return wmodels.RowsAffectedResponse{}, fmt.Errorf("delete card template %d: %w", id, err)
	}
	if rowsAffected == 0 {
		return wmodels.RowsAffectedResponse{}, webapp.NotFound(
			"card template not found",
			map[string]any{"id": id},
		)
	}

	return wmodels.RowsAffectedResponse{RowsAffected: rowsAffected}, nil
}

func (s *CardTemplateService) Detail(ctx context.Context, id int) (*models.CardTemplate, error) {
	if err := s.requireReady(); err != nil {
		return nil, err
	}
	if id <= 0 {
		return nil, webapp.BadRequest("card template id is required", nil)
	}

	result, err := webapp.FetchModel(
		ctx,
		s.DB,
		models.CardTemplateKey{ID: id},
		&models.CardTemplate{},
	)
	if err != nil {
		if errors.Is(err, ds.ErrNoRows) {
			return nil, webapp.NotFound("card template not found", map[string]any{"id": id})
		}
		return nil, fmt.Errorf("fetch card template %d: %w", id, err)
	}

	return result, nil
}

func (s *CardTemplateService) List(
	ctx context.Context,
	params modelbind.CollectionParams,
) (wmodels.CollectionResponse[*models.CardTemplateList], error) {
	if err := s.requireReady(); err != nil {
		return wmodels.CollectionResponse[*models.CardTemplateList]{}, err
	}

	rows, total, err := webapp.FetchCollectionModel(
		ctx,
		s.DB,
		&models.CardTemplateList{},
		params,
	)
	if err != nil {
		return wmodels.CollectionResponse[*models.CardTemplateList]{}, fmt.Errorf(
			"fetch card template collection: %w",
			err,
		)
	}

	return wmodels.CollectionResponse[*models.CardTemplateList]{Rows: rows, Agg: total}, nil
}

func normalizeAndValidateCardTemplate(model *models.CardTemplate) error {
	if err := normalizeCardConfigurationCode(&model.Code, "code"); err != nil {
		return err
	}
	model.Name = strings.TrimSpace(model.Name)
	if model.Name == "" {
		return webapp.BadRequest("name is required", nil)
	}
	model.Description = strings.TrimSpace(model.Description)
	normalizeOptionalCardTemplateMarketplaceCode(&model.MarketPlaceCode)
	if model.ProductKindID != nil && *model.ProductKindID <= 0 {
		return webapp.BadRequest("product_kind_id must be positive", nil)
	}

	return nil
}

func normalizeAndValidateCardTemplateUpdate(input *modelbind.ModelInput[*models.CardTemplate]) error {
	if input.IsPresent("code") {
		if err := normalizeCardConfigurationCode(&input.Model.Code, "code"); err != nil {
			return err
		}
	}
	if input.IsPresent("name") {
		input.Model.Name = strings.TrimSpace(input.Model.Name)
		if input.Model.Name == "" {
			return webapp.BadRequest("name is required", nil)
		}
	}
	if input.IsPresent("description") {
		input.Model.Description = strings.TrimSpace(input.Model.Description)
	}
	if input.IsPresent("marketplace_code") {
		normalizeOptionalCardTemplateMarketplaceCode(&input.Model.MarketPlaceCode)
	}
	if input.IsPresent("product_kind_id") &&
		input.Model.ProductKindID != nil &&
		*input.Model.ProductKindID <= 0 {
		return webapp.BadRequest("product_kind_id must be positive", nil)
	}

	return nil
}

func normalizeCardConfigurationCode(value *string, field string) error {
	*value = strings.TrimSpace(*value)
	if *value == "" {
		return webapp.BadRequest(field+" is required", nil)
	}
	if !cardConfigurationCodePattern.MatchString(*value) {
		return webapp.BadRequest(
			field+" must start with a lowercase letter and contain only lowercase letters, digits and underscores",
			nil,
		)
	}

	return nil
}

func normalizeOptionalCardConfigurationCode(value **string, field string) error {
	if *value == nil {
		return nil
	}

	normalized := strings.TrimSpace(**value)
	if normalized == "" {
		*value = nil
		return nil
	}
	if err := normalizeCardConfigurationCode(&normalized, field); err != nil {
		return err
	}
	*value = &normalized

	return nil
}

func normalizeOptionalCardTemplateMarketplaceCode(value **string) {
	if *value == nil {
		return
	}

	normalized := strings.TrimSpace(**value)
	if normalized == "" {
		*value = nil
		return
	}
	*value = &normalized
}

func (s *CardTemplateService) requireReady() error {
	if s.Session == nil {
		return apperrors.SessionRequired()
	}
	if s.DB == nil {
		return webapp.Internal("database is not initialized", nil)
	}

	return nil
}
