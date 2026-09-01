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

type CardBlockService struct {
	DB      ds.Provider
	Session session.Session
	QueryID string
}

func NewCardBlockService(ctx webapp.ServiceContext) any {
	return &CardBlockService{
		DB:      ctx.DB,
		Session: ctx.Session,
		QueryID: ctx.QueryID,
	}
}

func RegisterCardBlockService() {
	webapp.MustRegisterService(
		"CardBlock",
		&CardBlockService{},
		NewCardBlockService,
		webapp.WithCRUDNotifications(),
	)
}

func (s *CardBlockService) Create(
	ctx context.Context,
	input modelbind.ModelInput[*models.CardBlock],
) (map[string]any, error) {
	if err := s.requireReady(); err != nil {
		return nil, err
	}
	if input.Model == nil {
		return nil, webapp.BadRequest("card block input is required", nil)
	}
	if err := normalizeAndValidateCardBlock(input.Model); err != nil {
		return nil, err
	}

	result, err := webapp.InsertModelInput(ctx, s.DB, input, nil)
	if err != nil {
		return nil, fmt.Errorf("insert card block: %w", err)
	}

	return result, nil
}

func (s *CardBlockService) Update(
	ctx context.Context,
	input webapp.UpdateByKeysInput[*models.CardBlockKey, *models.CardBlock],
) (wmodels.RowsAffectedResponse, error) {
	if err := s.requireReady(); err != nil {
		return wmodels.RowsAffectedResponse{}, err
	}
	if input.Keys == nil || input.Keys.ID <= 0 {
		return wmodels.RowsAffectedResponse{}, webapp.BadRequest("card block id is required", nil)
	}
	if input.Input.Model == nil {
		return wmodels.RowsAffectedResponse{}, webapp.BadRequest("card block input is required", nil)
	}
	if err := normalizeAndValidateCardBlockUpdate(&input.Input); err != nil {
		return wmodels.RowsAffectedResponse{}, err
	}

	rowsAffected, err := webapp.UpdateModelInput(ctx, s.DB, input.Keys, input.Input, nil)
	if err != nil {
		return wmodels.RowsAffectedResponse{}, fmt.Errorf("update card block %d: %w", input.Keys.ID, err)
	}
	if rowsAffected == 0 {
		return wmodels.RowsAffectedResponse{}, webapp.NotFound(
			"card block not found",
			map[string]any{"id": input.Keys.ID},
		)
	}

	return wmodels.RowsAffectedResponse{RowsAffected: rowsAffected}, nil
}

func (s *CardBlockService) Delete(
	ctx context.Context,
	id int,
) (wmodels.RowsAffectedResponse, error) {
	if err := s.requireReady(); err != nil {
		return wmodels.RowsAffectedResponse{}, err
	}
	if id <= 0 {
		return wmodels.RowsAffectedResponse{}, webapp.BadRequest("card block id is required", nil)
	}

	rowsAffected, err := webapp.DeleteModel(
		ctx,
		s.DB,
		[]types.DBModel{models.CardBlockKey{ID: id}},
		nil,
	)
	if err != nil {
		return wmodels.RowsAffectedResponse{}, fmt.Errorf("delete card block %d: %w", id, err)
	}
	if rowsAffected == 0 {
		return wmodels.RowsAffectedResponse{}, webapp.NotFound(
			"card block not found",
			map[string]any{"id": id},
		)
	}

	return wmodels.RowsAffectedResponse{RowsAffected: rowsAffected}, nil
}

func (s *CardBlockService) Detail(ctx context.Context, id int) (*models.CardBlock, error) {
	if err := s.requireReady(); err != nil {
		return nil, err
	}
	if id <= 0 {
		return nil, webapp.BadRequest("card block id is required", nil)
	}

	result, err := webapp.FetchModel(
		ctx,
		s.DB,
		models.CardBlockKey{ID: id},
		&models.CardBlock{},
	)
	if err != nil {
		if errors.Is(err, ds.ErrNoRows) {
			return nil, webapp.NotFound("card block not found", map[string]any{"id": id})
		}
		return nil, fmt.Errorf("fetch card block %d: %w", id, err)
	}

	return result, nil
}

func (s *CardBlockService) List(
	ctx context.Context,
	params modelbind.CollectionParams,
) (wmodels.CollectionResponse[*models.CardBlockList], error) {
	if err := s.requireReady(); err != nil {
		return wmodels.CollectionResponse[*models.CardBlockList]{}, err
	}

	rows, total, err := webapp.FetchCollectionModel(
		ctx,
		s.DB,
		&models.CardBlockList{},
		params,
	)
	if err != nil {
		return wmodels.CollectionResponse[*models.CardBlockList]{}, fmt.Errorf(
			"fetch card block collection: %w",
			err,
		)
	}

	return wmodels.CollectionResponse[*models.CardBlockList]{Rows: rows, Agg: total}, nil
}

func normalizeAndValidateCardBlock(model *models.CardBlock) error {
	if err := normalizeCardConfigurationCode(&model.Code, "code"); err != nil {
		return err
	}
	model.Name = strings.TrimSpace(model.Name)
	if model.Name == "" {
		return webapp.BadRequest("name is required", nil)
	}
	model.Description = strings.TrimSpace(model.Description)

	return nil
}

func normalizeAndValidateCardBlockUpdate(input *modelbind.ModelInput[*models.CardBlock]) error {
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

	return nil
}

func (s *CardBlockService) requireReady() error {
	if s.Session == nil {
		return apperrors.SessionRequired()
	}
	if s.DB == nil {
		return webapp.Internal("database is not initialized", nil)
	}

	return nil
}
