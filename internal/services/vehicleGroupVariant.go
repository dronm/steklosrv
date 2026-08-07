package services

import (
	"context"
	"errors"
	"fmt"

	"github.com/dronm/ds/v4"
	"github.com/dronm/modelbind"
	"github.com/dronm/modelbind/types"

	"github.com/dronm/steklomarket/internal/apperrors"
	"github.com/dronm/steklomarket/internal/models"

	"github.com/dronm/session"
	"github.com/dronm/webapp"
	wmodels "github.com/dronm/webapp/models"
)

type VehicleGroupVariantService struct {
	DB      ds.Provider
	Session session.Session
	QueryID string
}

func NewVehicleGroupVariantService(ctx webapp.ServiceContext) any {
	return &VehicleGroupVariantService{
		DB:      ctx.DB,
		Session: ctx.Session,
		QueryID: ctx.QueryID,
	}
}

func RegisterVehicleGroupVariantService() {
	webapp.MustRegisterService(
		"VehicleGroupVariant",
		&VehicleGroupVariantService{},
		NewVehicleGroupVariantService,
		webapp.WithCRUDNotifications(),
	)
}

func (s *VehicleGroupVariantService) Create(ctx context.Context, input modelbind.ModelInput[*models.VehicleGroupVariant]) (map[string]any, error) {
	if s.Session == nil {
		return nil, apperrors.SessionRequired()
	}
	if err := s.requireDB(); err != nil {
		return nil, err
	}

	result, err := webapp.InsertModelInput(ctx, s.DB, input, nil)
	if err != nil {
		return nil, fmt.Errorf("insert vehicleGroupVariant: %w", err)
	}

	return result, nil
}

func (s *VehicleGroupVariantService) Update(
	ctx context.Context,
	input webapp.UpdateByKeysInput[*models.VehicleGroupVariantKey, *models.VehicleGroupVariant],
) (wmodels.RowsAffectedResponse, error) {
	if s.Session == nil {
		return wmodels.RowsAffectedResponse{}, apperrors.SessionRequired()
	}
	if err := s.requireDB(); err != nil {
		return wmodels.RowsAffectedResponse{}, err
	}

	if input.Keys == nil {
		return wmodels.RowsAffectedResponse{}, webapp.BadRequest("vehicleGroupVariant key is required", nil)
	}
	if input.Keys.ID <= 0 {
		return wmodels.RowsAffectedResponse{}, webapp.BadRequest("vehicleGroupVariant id is required", nil)
	}

	rowsAffected, err := webapp.UpdateModelInput(ctx, s.DB, input.Keys, input.Input, nil)
	if err != nil {
		return wmodels.RowsAffectedResponse{}, fmt.Errorf("update vehicleGroupVariant %d: %w", input.Keys.ID, err)
	}
	if rowsAffected == 0 {
		return wmodels.RowsAffectedResponse{}, webapp.NotFound("vehicleGroupVariant not found", map[string]any{"id": input.Keys.ID})
	}

	return wmodels.RowsAffectedResponse{RowsAffected: rowsAffected}, nil
}

func (s *VehicleGroupVariantService) Delete(ctx context.Context, id int) (wmodels.RowsAffectedResponse, error) {
	if s.Session == nil {
		return wmodels.RowsAffectedResponse{}, apperrors.SessionRequired()
	}
	if err := s.requireDB(); err != nil {
		return wmodels.RowsAffectedResponse{}, err
	}
	if id <= 0 {
		return wmodels.RowsAffectedResponse{}, webapp.BadRequest("vehicleGroupVariant id is required", nil)
	}

	rowsAffected, err := webapp.DeleteModel(ctx, s.DB, []types.DBModel{models.VehicleGroupVariantKey{ID: id}}, nil)
	if err != nil {
		return wmodels.RowsAffectedResponse{}, fmt.Errorf("delete vehicleGroupVariant %d: %w", id, err)
	}
	if rowsAffected == 0 {
		return wmodels.RowsAffectedResponse{}, webapp.NotFound("vehicleGroupVariant not found", map[string]any{"id": id})
	}

	return wmodels.RowsAffectedResponse{RowsAffected: rowsAffected}, nil
}

func (s *VehicleGroupVariantService) Detail(ctx context.Context, id int) (*models.VehicleGroupVariant, error) {
	if s.Session == nil {
		return nil, apperrors.SessionRequired()
	}
	if err := s.requireDB(); err != nil {
		return nil, err
	}
	if id <= 0 {
		return nil, webapp.BadRequest("vehicleGroupVariant id is required", nil)
	}

	result, err := webapp.FetchModel(ctx, s.DB, models.VehicleGroupVariantKey{ID: id}, &models.VehicleGroupVariant{})
	if err != nil {
		if errors.Is(err, ds.ErrNoRows) {
			return nil, webapp.NotFound("vehicleGroupVariant not found", map[string]any{"id": id})
		}
		return nil, fmt.Errorf("fetch vehicleGroupVariant %d: %w", id, err)
	}

	return result, nil
}

func (s *VehicleGroupVariantService) List(ctx context.Context, params modelbind.CollectionParams) (wmodels.CollectionResponse[*models.VehicleGroupVariantList], error) {
	if s.Session == nil {
		return wmodels.CollectionResponse[*models.VehicleGroupVariantList]{}, apperrors.SessionRequired()
	}
	if err := s.requireDB(); err != nil {
		return wmodels.CollectionResponse[*models.VehicleGroupVariantList]{}, err
	}

	rows, total, err := webapp.FetchCollectionModel(ctx, s.DB, &models.VehicleGroupVariantList{}, params)
	if err != nil {
		return wmodels.CollectionResponse[*models.VehicleGroupVariantList]{}, fmt.Errorf("fetch vehicleGroupVariant collection: %w", err)
	}

	return wmodels.CollectionResponse[*models.VehicleGroupVariantList]{Rows: rows, Agg: total}, nil
}

func (s *VehicleGroupVariantService) Merge(ctx context.Context, input models.VehicleGroupVariantMergeInput) (map[string]any, error) {
	if s.Session == nil {
		return nil, apperrors.SessionRequired()
	}
	if err := s.requireDB(); err != nil {
		return nil, err
	}
	if input.TargetArticleNum == "" {
		return nil, webapp.BadRequest("target_article_num is required", nil)
	}
	if input.OtherArticleNum == "" {
		return nil, webapp.BadRequest("other_article_num is required", nil)
	}

	poolConn, connID, err := s.DB.GetPrimary(ctx)
	if err != nil {
		return nil, fmt.Errorf("GetPrimary(): %w", err)
	}
	defer s.DB.Release(poolConn, connID)

	if _, err := poolConn.Conn().Exec(ctx, `SELECT public.vehicle_merge_group_variants($1, $2)`, input.TargetArticleNum, input.OtherArticleNum); err != nil {
		return nil, fmt.Errorf("merge vehicleGroupVariants: %w", err)
	}

	return map[string]any{
		"merged":             true,
		"target_article_num": input.TargetArticleNum,
		"other_article_num":  input.OtherArticleNum,
	}, nil
}

func (s *VehicleGroupVariantService) requireDB() error {
	if s.DB == nil {
		return webapp.Internal("database is not initialized", nil)
	}

	return nil
}
