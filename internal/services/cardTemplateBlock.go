package services

import (
	"context"
	"errors"
	"fmt"

	"github.com/dronm/ds/v4"
	"github.com/dronm/modelbind"
	"github.com/dronm/modelbind/types"
	"github.com/dronm/session"
	"github.com/dronm/steklomarket/internal/apperrors"
	"github.com/dronm/steklomarket/internal/models"
	"github.com/dronm/webapp"
	wmodels "github.com/dronm/webapp/models"
)

type CardTemplateBlockService struct {
	DB      ds.Provider
	Session session.Session
	QueryID string
}

func NewCardTemplateBlockService(ctx webapp.ServiceContext) any {
	return &CardTemplateBlockService{
		DB:      ctx.DB,
		Session: ctx.Session,
		QueryID: ctx.QueryID,
	}
}

func RegisterCardTemplateBlockService() {
	webapp.MustRegisterService(
		"CardTemplateBlock",
		&CardTemplateBlockService{},
		NewCardTemplateBlockService,
		webapp.WithCRUDNotifications(),
	)
}

func (s *CardTemplateBlockService) Create(
	ctx context.Context,
	input modelbind.ModelInput[*models.CardTemplateBlock],
) (map[string]any, error) {
	if err := s.requireReady(); err != nil {
		return nil, err
	}
	if input.Model == nil {
		return nil, webapp.BadRequest("card template block input is required", nil)
	}
	if err := validateCardTemplateBlock(input.Model); err != nil {
		return nil, err
	}

	result, err := webapp.InsertModelInput(ctx, s.DB, input, nil)
	if err != nil {
		return nil, fmt.Errorf("insert card template block: %w", err)
	}

	return result, nil
}

func (s *CardTemplateBlockService) Update(
	ctx context.Context,
	input webapp.UpdateByKeysInput[*models.CardTemplateBlockKey, *models.CardTemplateBlock],
) (wmodels.RowsAffectedResponse, error) {
	if err := s.requireReady(); err != nil {
		return wmodels.RowsAffectedResponse{}, err
	}
	if input.Keys == nil {
		return wmodels.RowsAffectedResponse{}, webapp.BadRequest("card template block key is required", nil)
	}
	if err := validateCardTemplateBlockKey(*input.Keys); err != nil {
		return wmodels.RowsAffectedResponse{}, err
	}
	if input.Input.Model == nil {
		return wmodels.RowsAffectedResponse{}, webapp.BadRequest("card template block input is required", nil)
	}
	if err := validateCardTemplateBlockUpdate(&input.Input); err != nil {
		return wmodels.RowsAffectedResponse{}, err
	}

	rowsAffected, err := webapp.UpdateModelInput(ctx, s.DB, input.Keys, input.Input, nil)
	if err != nil {
		return wmodels.RowsAffectedResponse{}, fmt.Errorf(
			"update card template block %d/%d: %w",
			input.Keys.CardTemplateID,
			input.Keys.CardBlockID,
			err,
		)
	}
	if rowsAffected == 0 {
		return wmodels.RowsAffectedResponse{}, cardTemplateBlockNotFound(*input.Keys)
	}

	return wmodels.RowsAffectedResponse{RowsAffected: rowsAffected}, nil
}

func (s *CardTemplateBlockService) Delete(
	ctx context.Context,
	key models.CardTemplateBlockKey,
) (wmodels.RowsAffectedResponse, error) {
	if err := s.requireReady(); err != nil {
		return wmodels.RowsAffectedResponse{}, err
	}
	if err := validateCardTemplateBlockKey(key); err != nil {
		return wmodels.RowsAffectedResponse{}, err
	}

	rowsAffected, err := webapp.DeleteModel(
		ctx,
		s.DB,
		[]types.DBModel{key},
		nil,
	)
	if err != nil {
		return wmodels.RowsAffectedResponse{}, fmt.Errorf(
			"delete card template block %d/%d: %w",
			key.CardTemplateID,
			key.CardBlockID,
			err,
		)
	}
	if rowsAffected == 0 {
		return wmodels.RowsAffectedResponse{}, cardTemplateBlockNotFound(key)
	}

	return wmodels.RowsAffectedResponse{RowsAffected: rowsAffected}, nil
}

func (s *CardTemplateBlockService) Detail(
	ctx context.Context,
	key models.CardTemplateBlockKey,
) (*models.CardTemplateBlock, error) {
	if err := s.requireReady(); err != nil {
		return nil, err
	}
	if err := validateCardTemplateBlockKey(key); err != nil {
		return nil, err
	}

	result, err := webapp.FetchModel(ctx, s.DB, key, &models.CardTemplateBlock{})
	if err != nil {
		if errors.Is(err, ds.ErrNoRows) {
			return nil, cardTemplateBlockNotFound(key)
		}
		return nil, fmt.Errorf(
			"fetch card template block %d/%d: %w",
			key.CardTemplateID,
			key.CardBlockID,
			err,
		)
	}

	return result, nil
}

func (s *CardTemplateBlockService) List(
	ctx context.Context,
	params modelbind.CollectionParams,
) (wmodels.CollectionResponse[*models.CardTemplateBlockList], error) {
	if err := s.requireReady(); err != nil {
		return wmodels.CollectionResponse[*models.CardTemplateBlockList]{}, err
	}

	rows, total, err := webapp.FetchCollectionModel(
		ctx,
		s.DB,
		&models.CardTemplateBlockList{},
		params,
	)
	if err != nil {
		return wmodels.CollectionResponse[*models.CardTemplateBlockList]{}, fmt.Errorf(
			"fetch card template block collection: %w",
			err,
		)
	}

	return wmodels.CollectionResponse[*models.CardTemplateBlockList]{Rows: rows, Agg: total}, nil
}

func validateCardTemplateBlock(model *models.CardTemplateBlock) error {
	if err := validateCardTemplateBlockKey(models.CardTemplateBlockKey{
		CardTemplateID: model.CardTemplateID,
		CardBlockID:    model.CardBlockID,
	}); err != nil {
		return err
	}
	if model.OutputField != "title" && model.OutputField != "description" {
		return webapp.BadRequest("output_field must be title or description", nil)
	}
	if model.SortOrder < 0 {
		return webapp.BadRequest("sort_order must not be negative", nil)
	}

	return nil
}

func validateCardTemplateBlockUpdate(input *modelbind.ModelInput[*models.CardTemplateBlock]) error {
	if input.IsPresent("card_template_id") && input.Model.CardTemplateID <= 0 {
		return webapp.BadRequest("card_template_id must be positive", nil)
	}
	if input.IsPresent("card_block_id") && input.Model.CardBlockID <= 0 {
		return webapp.BadRequest("card_block_id must be positive", nil)
	}
	if input.IsPresent("output_field") &&
		input.Model.OutputField != "title" &&
		input.Model.OutputField != "description" {
		return webapp.BadRequest("output_field must be title or description", nil)
	}
	if input.IsPresent("sort_order") && input.Model.SortOrder < 0 {
		return webapp.BadRequest("sort_order must not be negative", nil)
	}

	return nil
}

func validateCardTemplateBlockKey(key models.CardTemplateBlockKey) error {
	if key.CardTemplateID <= 0 {
		return webapp.BadRequest("card template id is required", nil)
	}
	if key.CardBlockID <= 0 {
		return webapp.BadRequest("card block id is required", nil)
	}

	return nil
}

func cardTemplateBlockNotFound(key models.CardTemplateBlockKey) error {
	return webapp.NotFound("card template block not found", map[string]any{
		"card_template_id": key.CardTemplateID,
		"card_block_id":    key.CardBlockID,
	})
}

func (s *CardTemplateBlockService) requireReady() error {
	if s.Session == nil {
		return apperrors.SessionRequired()
	}
	if s.DB == nil {
		return webapp.Internal("database is not initialized", nil)
	}

	return nil
}
