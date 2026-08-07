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

type GlassMountTypeService struct {
	DB      ds.Provider
	Session session.Session
	QueryID string
}

func NewGlassMountTypeService(ctx webapp.ServiceContext) any {
	return &GlassMountTypeService{
		DB:      ctx.DB,
		Session: ctx.Session,
		QueryID: ctx.QueryID,
	}
}

func RegisterGlassMountTypeService() {
	webapp.MustRegisterService(
		"GlassMountType",
		&GlassMountTypeService{},
		NewGlassMountTypeService,
		webapp.WithCRUDNotifications(),
	)
}

func (s *GlassMountTypeService) Create(
	ctx context.Context,
	input modelbind.ModelInput[*models.GlassMountType],
) (map[string]any, error) {
	if err := s.requireSession(); err != nil {
		return nil, err
	}
	if err := s.requireDB(); err != nil {
		return nil, err
	}

	result, err := webapp.InsertModelInput(ctx, s.DB, input, nil)
	if err != nil {
		return nil, fmt.Errorf("insert glass mount type: %w", err)
	}

	return result, nil
}

func (s *GlassMountTypeService) Update(
	ctx context.Context,
	input webapp.UpdateByKeysInput[*models.GlassMountTypeKey, *models.GlassMountType],
) (wmodels.RowsAffectedResponse, error) {
	if err := s.requireSession(); err != nil {
		return wmodels.RowsAffectedResponse{}, err
	}
	if err := s.requireDB(); err != nil {
		return wmodels.RowsAffectedResponse{}, err
	}
	if input.Keys == nil || input.Keys.Code == "" {
		return wmodels.RowsAffectedResponse{}, webapp.BadRequest("glass mount type code is required", nil)
	}

	rowsAffected, err := webapp.UpdateModelInput(ctx, s.DB, input.Keys, input.Input, nil)
	if err != nil {
		return wmodels.RowsAffectedResponse{}, fmt.Errorf("update glass mount type %s: %w", input.Keys.Code, err)
	}
	if rowsAffected == 0 {
		return wmodels.RowsAffectedResponse{}, webapp.NotFound(
			"glass mount type not found",
			map[string]any{"code": input.Keys.Code},
		)
	}

	return wmodels.RowsAffectedResponse{RowsAffected: rowsAffected}, nil
}

func (s *GlassMountTypeService) Delete(
	ctx context.Context,
	code string,
) (wmodels.RowsAffectedResponse, error) {
	if err := s.requireSession(); err != nil {
		return wmodels.RowsAffectedResponse{}, err
	}
	if err := s.requireDB(); err != nil {
		return wmodels.RowsAffectedResponse{}, err
	}
	if code == "" {
		return wmodels.RowsAffectedResponse{}, webapp.BadRequest("glass mount type code is required", nil)
	}

	rowsAffected, err := webapp.DeleteModel(
		ctx,
		s.DB,
		[]types.DBModel{models.GlassMountTypeKey{Code: code}},
		nil,
	)
	if err != nil {
		return wmodels.RowsAffectedResponse{}, fmt.Errorf("delete glass mount type %s: %w", code, err)
	}
	if rowsAffected == 0 {
		return wmodels.RowsAffectedResponse{}, webapp.NotFound(
			"glass mount type not found",
			map[string]any{"code": code},
		)
	}

	return wmodels.RowsAffectedResponse{RowsAffected: rowsAffected}, nil
}

func (s *GlassMountTypeService) Detail(
	ctx context.Context,
	code string,
) (*models.GlassMountType, error) {
	if err := s.requireSession(); err != nil {
		return nil, err
	}
	if err := s.requireDB(); err != nil {
		return nil, err
	}
	if code == "" {
		return nil, webapp.BadRequest("glass mount type code is required", nil)
	}

	result, err := webapp.FetchModel(
		ctx,
		s.DB,
		models.GlassMountTypeKey{Code: code},
		&models.GlassMountType{},
	)
	if err != nil {
		if errors.Is(err, ds.ErrNoRows) {
			return nil, webapp.NotFound("glass mount type not found", map[string]any{"code": code})
		}
		return nil, fmt.Errorf("fetch glass mount type %s: %w", code, err)
	}

	return result, nil
}

func (s *GlassMountTypeService) List(
	ctx context.Context,
	params modelbind.CollectionParams,
) (wmodels.CollectionResponse[*models.GlassMountType], error) {
	if err := s.requireSession(); err != nil {
		return wmodels.CollectionResponse[*models.GlassMountType]{}, err
	}
	if err := s.requireDB(); err != nil {
		return wmodels.CollectionResponse[*models.GlassMountType]{}, err
	}

	rows, total, err := webapp.FetchCollectionModel(ctx, s.DB, &models.GlassMountType{}, params)
	if err != nil {
		return wmodels.CollectionResponse[*models.GlassMountType]{}, fmt.Errorf(
			"fetch glass mount type collection: %w",
			err,
		)
	}

	return wmodels.CollectionResponse[*models.GlassMountType]{
		Rows: rows,
		Agg:  total,
	}, nil
}

func (s *GlassMountTypeService) requireSession() error {
	if s.Session == nil {
		return apperrors.SessionRequired()
	}

	return nil
}

func (s *GlassMountTypeService) requireDB() error {
	if s.DB == nil {
		return webapp.Internal("database is not initialized", nil)
	}

	return nil
}
