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

type GlassFeatureParameterService struct {
	DB      ds.Provider
	Session session.Session
	QueryID string
}

func NewGlassFeatureParameterService(ctx webapp.ServiceContext) any {
	return &GlassFeatureParameterService{DB: ctx.DB, Session: ctx.Session, QueryID: ctx.QueryID}
}

func RegisterGlassFeatureParameterService() {
	webapp.MustRegisterService(
		"GlassFeatureParameter",
		&GlassFeatureParameterService{},
		NewGlassFeatureParameterService,
		webapp.WithCRUDNotifications(),
	)
}

func (s *GlassFeatureParameterService) Create(
	ctx context.Context,
	input modelbind.ModelInput[*models.GlassFeatureParameter],
) (map[string]any, error) {
	if err := requireCatalogueService(s.Session, s.DB); err != nil {
		return nil, err
	}
	if err := validateGlassFeatureParameterInput(input); err != nil {
		return nil, err
	}
	result, err := webapp.InsertModelInput(ctx, s.DB, input, nil)
	if err != nil {
		return nil, fmt.Errorf("insert glass feature parameter: %w", err)
	}
	return result, nil
}

func (s *GlassFeatureParameterService) Update(
	ctx context.Context,
	input webapp.UpdateByKeysInput[*models.GlassFeatureParameterKey, *models.GlassFeatureParameter],
) (wmodels.RowsAffectedResponse, error) {
	if err := requireCatalogueService(s.Session, s.DB); err != nil {
		return wmodels.RowsAffectedResponse{}, err
	}
	if input.Keys == nil || input.Keys.Code == "" {
		return wmodels.RowsAffectedResponse{}, webapp.BadRequest("feature parameter code is required", nil)
	}
	if input.Input.IsPresent("code") {
		return wmodels.RowsAffectedResponse{}, webapp.BadRequest("code is immutable", nil)
	}
	if err := validateGlassFeatureParameterInput(input.Input); err != nil {
		return wmodels.RowsAffectedResponse{}, err
	}
	rowsAffected, err := webapp.UpdateModelInput(ctx, s.DB, input.Keys, input.Input, nil)
	if err != nil {
		return wmodels.RowsAffectedResponse{}, fmt.Errorf("update glass feature parameter %s: %w", input.Keys.Code, err)
	}
	if rowsAffected == 0 {
		return wmodels.RowsAffectedResponse{}, webapp.NotFound("glass feature parameter not found", map[string]any{"code": input.Keys.Code})
	}
	return wmodels.RowsAffectedResponse{RowsAffected: rowsAffected}, nil
}

func (s *GlassFeatureParameterService) Delete(
	ctx context.Context,
	code string,
) (wmodels.RowsAffectedResponse, error) {
	if err := requireCatalogueService(s.Session, s.DB); err != nil {
		return wmodels.RowsAffectedResponse{}, err
	}
	if code == "" {
		return wmodels.RowsAffectedResponse{}, webapp.BadRequest("feature parameter code is required", nil)
	}
	rowsAffected, err := webapp.DeleteModel(ctx, s.DB, []types.DBModel{models.GlassFeatureParameterKey{Code: code}}, nil)
	if err != nil {
		return wmodels.RowsAffectedResponse{}, fmt.Errorf("delete glass feature parameter %s: %w", code, err)
	}
	if rowsAffected == 0 {
		return wmodels.RowsAffectedResponse{}, webapp.NotFound("glass feature parameter not found", map[string]any{"code": code})
	}
	return wmodels.RowsAffectedResponse{RowsAffected: rowsAffected}, nil
}

func (s *GlassFeatureParameterService) Detail(
	ctx context.Context,
	code string,
) (*models.GlassFeatureParameter, error) {
	if err := requireCatalogueService(s.Session, s.DB); err != nil {
		return nil, err
	}
	result, err := webapp.FetchModel(ctx, s.DB, models.GlassFeatureParameterKey{Code: code}, &models.GlassFeatureParameter{})
	if err != nil {
		if errors.Is(err, ds.ErrNoRows) {
			return nil, webapp.NotFound("glass feature parameter not found", map[string]any{"code": code})
		}
		return nil, fmt.Errorf("fetch glass feature parameter %s: %w", code, err)
	}
	return result, nil
}

func (s *GlassFeatureParameterService) List(
	ctx context.Context,
	params modelbind.CollectionParams,
) (wmodels.CollectionResponse[*models.GlassFeatureParameter], error) {
	if err := requireCatalogueService(s.Session, s.DB); err != nil {
		return wmodels.CollectionResponse[*models.GlassFeatureParameter]{}, err
	}
	rows, total, err := webapp.FetchCollectionModel(ctx, s.DB, &models.GlassFeatureParameter{}, params)
	if err != nil {
		return wmodels.CollectionResponse[*models.GlassFeatureParameter]{}, fmt.Errorf("fetch glass feature parameter collection: %w", err)
	}
	return wmodels.CollectionResponse[*models.GlassFeatureParameter]{Rows: rows, Agg: total}, nil
}

func validateGlassFeatureParameterInput(input modelbind.ModelInput[*models.GlassFeatureParameter]) error {
	if input.Model == nil {
		return webapp.BadRequest("glass feature parameter input is required", nil)
	}
	if input.IsPresent("allows_multiple") && input.Model.AllowsMultiple &&
		input.IsPresent("value_type") && input.Model.ValueType != models.GlassFeatureParameterValueTypeCatalogue {
		return webapp.BadRequest("only catalogue parameters may allow multiple values", nil)
	}
	if input.IsPresent("sort_order") && input.Model.SortOrder <= 0 {
		return webapp.BadRequest("sort_order must be positive", nil)
	}
	return nil
}

func requireCatalogueService(sess session.Session, db ds.Provider) error {
	if sess == nil {
		return apperrors.SessionRequired()
	}
	if db == nil {
		return webapp.Internal("database is not initialized", nil)
	}
	return nil
}
