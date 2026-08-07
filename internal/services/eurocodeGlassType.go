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

type EurocodeGlassTypeService struct {
	DB      ds.Provider
	Session session.Session
	QueryID string
}

func NewEurocodeGlassTypeService(ctx webapp.ServiceContext) any {
	return &EurocodeGlassTypeService{
		DB:      ctx.DB,
		Session: ctx.Session,
		QueryID: ctx.QueryID,
	}
}

func RegisterEurocodeGlassTypeService() {
	webapp.MustRegisterService(
		"EurocodeGlassType",
		&EurocodeGlassTypeService{},
		NewEurocodeGlassTypeService,
		webapp.WithCRUDNotifications(),
	)
}

func (s *EurocodeGlassTypeService) Create(
	ctx context.Context,
	input modelbind.ModelInput[*models.EurocodeGlassType],
) (map[string]any, error) {
	if err := s.requireSession(); err != nil {
		return nil, err
	}
	if err := s.requireDB(); err != nil {
		return nil, err
	}

	result, err := webapp.InsertModelInput(ctx, s.DB, input, nil)
	if err != nil {
		return nil, fmt.Errorf("insert Eurocode glass type: %w", err)
	}

	return result, nil
}

func (s *EurocodeGlassTypeService) Update(
	ctx context.Context,
	input webapp.UpdateByKeysInput[*models.EurocodeGlassTypeKey, *models.EurocodeGlassType],
) (wmodels.RowsAffectedResponse, error) {
	if err := s.requireSession(); err != nil {
		return wmodels.RowsAffectedResponse{}, err
	}
	if err := s.requireDB(); err != nil {
		return wmodels.RowsAffectedResponse{}, err
	}
	if input.Keys == nil || input.Keys.Code == "" {
		return wmodels.RowsAffectedResponse{}, webapp.BadRequest("Eurocode glass type code is required", nil)
	}

	rowsAffected, err := webapp.UpdateModelInput(ctx, s.DB, input.Keys, input.Input, nil)
	if err != nil {
		return wmodels.RowsAffectedResponse{}, fmt.Errorf("update Eurocode glass type %s: %w", input.Keys.Code, err)
	}
	if rowsAffected == 0 {
		return wmodels.RowsAffectedResponse{}, webapp.NotFound(
			"Eurocode glass type not found",
			map[string]any{"code": input.Keys.Code},
		)
	}

	return wmodels.RowsAffectedResponse{RowsAffected: rowsAffected}, nil
}

func (s *EurocodeGlassTypeService) Delete(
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
		return wmodels.RowsAffectedResponse{}, webapp.BadRequest("Eurocode glass type code is required", nil)
	}

	rowsAffected, err := webapp.DeleteModel(
		ctx,
		s.DB,
		[]types.DBModel{models.EurocodeGlassTypeKey{Code: code}},
		nil,
	)
	if err != nil {
		return wmodels.RowsAffectedResponse{}, fmt.Errorf("delete Eurocode glass type %s: %w", code, err)
	}
	if rowsAffected == 0 {
		return wmodels.RowsAffectedResponse{}, webapp.NotFound(
			"Eurocode glass type not found",
			map[string]any{"code": code},
		)
	}

	return wmodels.RowsAffectedResponse{RowsAffected: rowsAffected}, nil
}

func (s *EurocodeGlassTypeService) Detail(
	ctx context.Context,
	code string,
) (*models.EurocodeGlassType, error) {
	if err := s.requireSession(); err != nil {
		return nil, err
	}
	if err := s.requireDB(); err != nil {
		return nil, err
	}
	if code == "" {
		return nil, webapp.BadRequest("Eurocode glass type code is required", nil)
	}

	result, err := webapp.FetchModel(
		ctx,
		s.DB,
		models.EurocodeGlassTypeKey{Code: code},
		&models.EurocodeGlassType{},
	)
	if err != nil {
		if errors.Is(err, ds.ErrNoRows) {
			return nil, webapp.NotFound("Eurocode glass type not found", map[string]any{"code": code})
		}
		return nil, fmt.Errorf("fetch Eurocode glass type %s: %w", code, err)
	}

	return result, nil
}

func (s *EurocodeGlassTypeService) List(
	ctx context.Context,
	params modelbind.CollectionParams,
) (wmodels.CollectionResponse[*models.EurocodeGlassType], error) {
	if err := s.requireSession(); err != nil {
		return wmodels.CollectionResponse[*models.EurocodeGlassType]{}, err
	}
	if err := s.requireDB(); err != nil {
		return wmodels.CollectionResponse[*models.EurocodeGlassType]{}, err
	}

	rows, total, err := webapp.FetchCollectionModel(ctx, s.DB, &models.EurocodeGlassType{}, params)
	if err != nil {
		return wmodels.CollectionResponse[*models.EurocodeGlassType]{}, fmt.Errorf(
			"fetch Eurocode glass type collection: %w",
			err,
		)
	}

	return wmodels.CollectionResponse[*models.EurocodeGlassType]{
		Rows: rows,
		Agg:  total,
	}, nil
}

func (s *EurocodeGlassTypeService) requireSession() error {
	if s.Session == nil {
		return apperrors.SessionRequired()
	}

	return nil
}

func (s *EurocodeGlassTypeService) requireDB() error {
	if s.DB == nil {
		return webapp.Internal("database is not initialized", nil)
	}

	return nil
}
