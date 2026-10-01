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

type MediaBankEntryCategoryService struct {
	DB      ds.Provider
	Session session.Session
	QueryID string
}

func NewMediaBankEntryCategoryService(ctx webapp.ServiceContext) any {
	return &MediaBankEntryCategoryService{
		DB:      ctx.DB,
		Session: ctx.Session,
		QueryID: ctx.QueryID,
	}
}

func RegisterMediaBankEntryCategoryService() {
	webapp.MustRegisterService(
		"MediaBankEntryCategory",
		&MediaBankEntryCategoryService{},
		NewMediaBankEntryCategoryService,
		webapp.WithCRUDNotifications(),
	)
}

func (s *MediaBankEntryCategoryService) Create(
	ctx context.Context,
	input modelbind.ModelInput[*models.MediaBankEntryCategory],
) (map[string]any, error) {
	if err := s.requireSession(); err != nil {
		return nil, err
	}
	if err := s.requireDB(); err != nil {
		return nil, err
	}

	if input.Model == nil {
		return nil, webapp.BadRequest("category input is required", nil)
	}
	if err := validateMediaBankEntryCategory(input.Model); err != nil {
		return nil, err
	}
	result, err := webapp.InsertModelInput(ctx, s.DB, input, nil)
	if err != nil {
		return nil, fmt.Errorf("insert mediaBankEntryCategory: %w", err)
	}

	return result, nil
}

func (s *MediaBankEntryCategoryService) Update(
	ctx context.Context,
	input webapp.UpdateByKeysInput[*models.MediaBankEntryCategoryKey, *models.MediaBankEntryCategory],
) (wmodels.RowsAffectedResponse, error) {
	if err := s.requireSession(); err != nil {
		return wmodels.RowsAffectedResponse{}, err
	}
	if err := s.requireDB(); err != nil {
		return wmodels.RowsAffectedResponse{}, err
	}
	if input.Keys == nil || input.Keys.ID <= 0 {
		return wmodels.RowsAffectedResponse{}, webapp.BadRequest("mediaBankEntryCategory id is required", nil)
	}

	if input.Input.Model == nil {
		return wmodels.RowsAffectedResponse{}, webapp.BadRequest("category input is required", nil)
	}
	if input.Input.IsPresent("code") {
		if err := validateMediaBankCode(input.Input.Model.Code, "code"); err != nil {
			return wmodels.RowsAffectedResponse{}, err
		}
		input.Input.Model.Code = strings.TrimSpace(input.Input.Model.Code)
	}
	if input.Input.IsPresent("name") {
		input.Input.Model.Name = strings.TrimSpace(input.Input.Model.Name)
		if input.Input.Model.Name == "" {
			return wmodels.RowsAffectedResponse{}, webapp.BadRequest("name is required", nil)
		}
	}
	rowsAffected, err := webapp.UpdateModelInput(ctx, s.DB, input.Keys, input.Input, nil)
	if err != nil {
		return wmodels.RowsAffectedResponse{}, fmt.Errorf("update mediaBankEntryCategory %d: %w", input.Keys.ID, err)
	}
	if rowsAffected == 0 {
		return wmodels.RowsAffectedResponse{}, webapp.NotFound(
			"mediaBankEntryCategory not found",
			map[string]any{"id": input.Keys.ID},
		)
	}

	return wmodels.RowsAffectedResponse{RowsAffected: rowsAffected}, nil
}

func (s *MediaBankEntryCategoryService) Delete(
	ctx context.Context,
	id int,
) (wmodels.RowsAffectedResponse, error) {
	if err := s.requireSession(); err != nil {
		return wmodels.RowsAffectedResponse{}, err
	}
	if err := s.requireDB(); err != nil {
		return wmodels.RowsAffectedResponse{}, err
	}
	if id <= 0 {
		return wmodels.RowsAffectedResponse{}, webapp.BadRequest("mediaBankEntryCategory id is required", nil)
	}

	rowsAffected, err := webapp.DeleteModel(
		ctx,
		s.DB,
		[]types.DBModel{models.MediaBankEntryCategoryKey{ID: id}},
		nil,
	)
	if err != nil {
		return wmodels.RowsAffectedResponse{}, fmt.Errorf("delete mediaBankEntryCategory %d: %w", id, err)
	}
	if rowsAffected == 0 {
		return wmodels.RowsAffectedResponse{}, webapp.NotFound(
			"mediaBankEntryCategory not found",
			map[string]any{"id": id},
		)
	}

	return wmodels.RowsAffectedResponse{RowsAffected: rowsAffected}, nil
}

func (s *MediaBankEntryCategoryService) Detail(
	ctx context.Context,
	id int,
) (*models.MediaBankEntryCategory, error) {
	if err := s.requireSession(); err != nil {
		return nil, err
	}
	if err := s.requireDB(); err != nil {
		return nil, err
	}
	if id <= 0 {
		return nil, webapp.BadRequest("mediaBankEntryCategory id is required", nil)
	}

	result, err := webapp.FetchModel(
		ctx,
		s.DB,
		models.MediaBankEntryCategoryKey{ID: id},
		&models.MediaBankEntryCategory{},
	)
	if err != nil {
		if errors.Is(err, ds.ErrNoRows) {
			return nil, webapp.NotFound("mediaBankEntryCategory not found", map[string]any{"id": id})
		}
		return nil, fmt.Errorf("fetch mediaBankEntryCategory %d: %w", id, err)
	}

	return result, nil
}

func (s *MediaBankEntryCategoryService) List(
	ctx context.Context,
	params modelbind.CollectionParams,
) (wmodels.CollectionResponse[*models.MediaBankEntryCategory], error) {
	if err := s.requireSession(); err != nil {
		return wmodels.CollectionResponse[*models.MediaBankEntryCategory]{}, err
	}
	if err := s.requireDB(); err != nil {
		return wmodels.CollectionResponse[*models.MediaBankEntryCategory]{}, err
	}

	rows, total, err := webapp.FetchCollectionModel(ctx, s.DB, &models.MediaBankEntryCategory{}, params)
	if err != nil {
		return wmodels.CollectionResponse[*models.MediaBankEntryCategory]{}, fmt.Errorf(
			"fetch mediaBankEntryCategory collection: %w",
			err,
		)
	}

	return wmodels.CollectionResponse[*models.MediaBankEntryCategory]{
		Rows: rows,
		Agg:  total,
	}, nil
}

func (s *MediaBankEntryCategoryService) requireSession() error {
	if s.Session == nil {
		return apperrors.SessionRequired()
	}

	return nil
}

func (s *MediaBankEntryCategoryService) requireDB() error {
	if s.DB == nil {
		return webapp.Internal("database is not initialized", nil)
	}

	return nil
}

func validateMediaBankEntryCategory(category *models.MediaBankEntryCategory) error {
	if err := validateMediaBankCode(category.Code, "code"); err != nil {
		return err
	}
	category.Code = strings.TrimSpace(category.Code)
	category.Name = strings.TrimSpace(category.Name)
	if category.Name == "" {
		return webapp.BadRequest("name is required", nil)
	}
	return nil
}
