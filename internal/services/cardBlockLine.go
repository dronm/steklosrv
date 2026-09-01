package services

import (
	"context"
	"errors"
	"fmt"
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

type CardBlockLineService struct {
	DB      ds.Provider
	Session session.Session
	QueryID string
}

func NewCardBlockLineService(ctx webapp.ServiceContext) any {
	return &CardBlockLineService{
		DB:      ctx.DB,
		Session: ctx.Session,
		QueryID: ctx.QueryID,
	}
}

func RegisterCardBlockLineService() {
	webapp.MustRegisterService(
		"CardBlockLine",
		&CardBlockLineService{},
		NewCardBlockLineService,
		webapp.WithCRUDNotifications(),
	)
}

func (s *CardBlockLineService) Create(
	ctx context.Context,
	input modelbind.ModelInput[*models.CardBlockLine],
) (map[string]any, error) {
	if err := s.requireReady(); err != nil {
		return nil, err
	}
	if input.Model == nil {
		return nil, webapp.BadRequest("card block line input is required", nil)
	}
	if err := normalizeAndValidateCardBlockLine(input.Model); err != nil {
		return nil, err
	}

	result, err := webapp.InsertModelInput(ctx, s.DB, input, nil)
	if err != nil {
		return nil, fmt.Errorf("insert card block line: %w", err)
	}

	return result, nil
}

func (s *CardBlockLineService) Update(
	ctx context.Context,
	input webapp.UpdateByKeysInput[*models.CardBlockLineKey, *models.CardBlockLine],
) (wmodels.RowsAffectedResponse, error) {
	if err := s.requireReady(); err != nil {
		return wmodels.RowsAffectedResponse{}, err
	}
	if input.Keys == nil || input.Keys.ID <= 0 {
		return wmodels.RowsAffectedResponse{}, webapp.BadRequest("card block line id is required", nil)
	}
	if input.Input.Model == nil {
		return wmodels.RowsAffectedResponse{}, webapp.BadRequest("card block line input is required", nil)
	}
	if err := normalizeAndValidateCardBlockLineUpdate(&input.Input); err != nil {
		return wmodels.RowsAffectedResponse{}, err
	}

	rowsAffected, err := webapp.UpdateModelInput(ctx, s.DB, input.Keys, input.Input, nil)
	if err != nil {
		return wmodels.RowsAffectedResponse{}, fmt.Errorf("update card block line %d: %w", input.Keys.ID, err)
	}
	if rowsAffected == 0 {
		return wmodels.RowsAffectedResponse{}, webapp.NotFound(
			"card block line not found",
			map[string]any{"id": input.Keys.ID},
		)
	}

	return wmodels.RowsAffectedResponse{RowsAffected: rowsAffected}, nil
}

func (s *CardBlockLineService) Delete(
	ctx context.Context,
	id int,
) (wmodels.RowsAffectedResponse, error) {
	if err := s.requireReady(); err != nil {
		return wmodels.RowsAffectedResponse{}, err
	}
	if id <= 0 {
		return wmodels.RowsAffectedResponse{}, webapp.BadRequest("card block line id is required", nil)
	}

	rowsAffected, err := webapp.DeleteModel(
		ctx,
		s.DB,
		[]types.DBModel{models.CardBlockLineKey{ID: id}},
		nil,
	)
	if err != nil {
		return wmodels.RowsAffectedResponse{}, fmt.Errorf("delete card block line %d: %w", id, err)
	}
	if rowsAffected == 0 {
		return wmodels.RowsAffectedResponse{}, webapp.NotFound(
			"card block line not found",
			map[string]any{"id": id},
		)
	}

	return wmodels.RowsAffectedResponse{RowsAffected: rowsAffected}, nil
}

func (s *CardBlockLineService) Detail(ctx context.Context, id int) (*models.CardBlockLine, error) {
	if err := s.requireReady(); err != nil {
		return nil, err
	}
	if id <= 0 {
		return nil, webapp.BadRequest("card block line id is required", nil)
	}

	result, err := webapp.FetchModel(
		ctx,
		s.DB,
		models.CardBlockLineKey{ID: id},
		&models.CardBlockLine{},
	)
	if err != nil {
		if errors.Is(err, ds.ErrNoRows) {
			return nil, webapp.NotFound("card block line not found", map[string]any{"id": id})
		}
		return nil, fmt.Errorf("fetch card block line %d: %w", id, err)
	}

	return result, nil
}

func (s *CardBlockLineService) List(
	ctx context.Context,
	params modelbind.CollectionParams,
) (wmodels.CollectionResponse[*models.CardBlockLineList], error) {
	if err := s.requireReady(); err != nil {
		return wmodels.CollectionResponse[*models.CardBlockLineList]{}, err
	}

	rows, total, err := webapp.FetchCollectionModel(
		ctx,
		s.DB,
		&models.CardBlockLineList{},
		params,
	)
	if err != nil {
		return wmodels.CollectionResponse[*models.CardBlockLineList]{}, fmt.Errorf(
			"fetch card block line collection: %w",
			err,
		)
	}

	return wmodels.CollectionResponse[*models.CardBlockLineList]{Rows: rows, Agg: total}, nil
}

func normalizeAndValidateCardBlockLine(model *models.CardBlockLine) error {
	if model.CardBlockID <= 0 {
		return webapp.BadRequest("card_block_id must be positive", nil)
	}
	if err := normalizeCardConfigurationCode(&model.Code, "code"); err != nil {
		return err
	}
	model.Name = strings.TrimSpace(model.Name)
	if model.Name == "" {
		return webapp.BadRequest("name is required", nil)
	}
	if model.SortOrder < 0 {
		return webapp.BadRequest("sort_order must not be negative", nil)
	}
	if err := normalizeOptionalCardConfigurationCode(&model.RendererCode, "renderer_code"); err != nil {
		return err
	}
	if err := normalizeOptionalCardConfigurationCode(&model.SelectionGroup, "selection_group"); err != nil {
		return err
	}
	if model.Priority < 0 {
		return webapp.BadRequest("priority must not be negative", nil)
	}
	if model.Condition == nil {
		return webapp.BadRequest("condition is required", nil)
	}
	if model.Params == nil {
		return webapp.BadRequest("params is required", nil)
	}
	if strings.TrimSpace(model.TextTemplate) == "" && model.RendererCode == nil {
		return webapp.BadRequest("text_template or renderer_code is required", nil)
	}

	return nil
}

func normalizeAndValidateCardBlockLineUpdate(input *modelbind.ModelInput[*models.CardBlockLine]) error {
	if input.IsPresent("card_block_id") && input.Model.CardBlockID <= 0 {
		return webapp.BadRequest("card_block_id must be positive", nil)
	}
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
	if input.IsPresent("sort_order") && input.Model.SortOrder < 0 {
		return webapp.BadRequest("sort_order must not be negative", nil)
	}
	if input.IsPresent("renderer_code") {
		if err := normalizeOptionalCardConfigurationCode(
			&input.Model.RendererCode,
			"renderer_code",
		); err != nil {
			return err
		}
	}
	if input.IsPresent("selection_group") {
		if err := normalizeOptionalCardConfigurationCode(
			&input.Model.SelectionGroup,
			"selection_group",
		); err != nil {
			return err
		}
	}
	if input.IsPresent("priority") && input.Model.Priority < 0 {
		return webapp.BadRequest("priority must not be negative", nil)
	}
	if input.IsPresent("condition") && input.Model.Condition == nil {
		return webapp.BadRequest("condition must be an object", nil)
	}
	if input.IsPresent("params") && input.Model.Params == nil {
		return webapp.BadRequest("params must be an object", nil)
	}

	return nil
}

func (s *CardBlockLineService) requireReady() error {
	if s.Session == nil {
		return apperrors.SessionRequired()
	}
	if s.DB == nil {
		return webapp.Internal("database is not initialized", nil)
	}

	return nil
}
