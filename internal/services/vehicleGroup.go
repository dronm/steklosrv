package services

import (
	"context"
	"errors"
	"fmt"

	"github.com/dronm/ds/v4"
	"github.com/dronm/modelbind"
	"github.com/dronm/modelbind/types"
	"github.com/jackc/pgx/v5"

	"github.com/dronm/steklomarket/internal/apperrors"
	"github.com/dronm/steklomarket/internal/models"

	"github.com/dronm/session"
	"github.com/dronm/webapp"
	wmodels "github.com/dronm/webapp/models"
)

// const WorldCode string = "WD"

type VehicleGroupService struct {
	DB      ds.Provider
	Session session.Session
	QueryID string
}

func NewVehicleGroupService(ctx webapp.ServiceContext) any {
	return &VehicleGroupService{
		DB:      ctx.DB,
		Session: ctx.Session,
		QueryID: ctx.QueryID,
	}
}

func RegisterVehicleGroupService() {
	webapp.MustRegisterService(
		"VehicleGroup",
		&VehicleGroupService{},
		NewVehicleGroupService,
		webapp.WithCRUDNotifications(),
	)
}

func (s *VehicleGroupService) Create(ctx context.Context, input models.VehicleGroupCreateInput) (map[string]any, error) {
	if s.Session == nil {
		return nil, apperrors.SessionRequired()
	}
	if err := s.requireDB(); err != nil {
		return nil, err
	}
	if err := validateVehicleGroupCreateInput(input); err != nil {
		return nil, err
	}

	poolConn, connID, err := s.DB.GetPrimary(ctx)
	if err != nil {
		return nil, fmt.Errorf("GetPrimary(): %w", err)
	}
	defer s.DB.Release(poolConn, connID)

	conn := poolConn.Conn()
	tx, err := conn.Begin(ctx)
	if err != nil {
		return nil, fmt.Errorf("begin vehicleGroup create: %w", err)
	}
	defer func() { _ = tx.Rollback(ctx) }()

	var groupID int
	if err := tx.QueryRow(ctx,
		`INSERT INTO public.vehicle_groups (
			vehicle_model_id,
			generation_num,
			generation_code,
			generation_descr_type,
			eurocode,
			article_num,
			is_active,
			name_cache
		) VALUES ($1, $2, $3, $4, $5, $6, $7, $8)
		RETURNING id`,
		input.VehicleModelID,
		input.GenerationNum,
		input.GenerationCode,
		vehicleGroupDescrType(input.GenerationDescrType),
		input.Eurocode,
		input.ArticleNum,
		input.IsActive,
		input.NameCache,
	).Scan(&groupID); err != nil {
		return nil, fmt.Errorf("insert vehicleGroup: %w", err)
	}

	baseArticleNum := input.BaseVariant.ArticleNum
	if baseArticleNum == "" {
		baseArticleNum = input.ArticleNum
	}
	baseIsActive := input.BaseVariant.IsActive
	if !baseIsActive {
		baseIsActive = true
	}

	// str := WorldCode
	// input.BaseVariant.RegionCode = &str

	var baseVariantID int
	if err := tx.QueryRow(ctx,
		`INSERT INTO public.vehicle_group_variants (
			vehicle_group_id,
			article_num,
			is_base,
			year_from,
			year_to,
			region_code,
			restyling_num,
			name_cache,
			is_active
		) VALUES ($1, $2, TRUE, $3, $4, $5, $6, $7, $8)
		RETURNING id`,
		groupID,
		baseArticleNum,
		input.BaseVariant.YearFrom,
		input.BaseVariant.YearTo,
		input.BaseVariant.RegionCode,
		input.BaseVariant.RestylingNum,
		input.BaseVariant.NameCache,
		baseIsActive,
	).Scan(&baseVariantID); err != nil {
		return nil, fmt.Errorf("insert base vehicleGroupVariant: %w", err)
	}

	if err := tx.Commit(ctx); err != nil {
		return nil, fmt.Errorf("commit vehicleGroup create: %w", err)
	}

	return map[string]any{
		"id":              groupID,
		"base_variant_id": baseVariantID,
	}, nil
}

func (s *VehicleGroupService) Update(
	ctx context.Context,
	input webapp.UpdateByKeysInput[*models.VehicleGroupKey, *models.VehicleGroup],
) (wmodels.RowsAffectedResponse, error) {
	if s.Session == nil {
		return wmodels.RowsAffectedResponse{}, apperrors.SessionRequired()
	}
	if err := s.requireDB(); err != nil {
		return wmodels.RowsAffectedResponse{}, err
	}

	if input.Keys == nil {
		return wmodels.RowsAffectedResponse{}, webapp.BadRequest("vehicleGroup key is required", nil)
	}

	if input.Keys.ID <= 0 {
		return wmodels.RowsAffectedResponse{}, webapp.BadRequest("vehicleGroup id is required", nil)
	}

	rowsAffected, err := webapp.UpdateModelInput(
		ctx,
		s.DB,
		input.Keys,
		input.Input,
		nil,
	)
	if err != nil {
		return wmodels.RowsAffectedResponse{}, fmt.Errorf("update vehicleGroup %d: %w", input.Keys.ID, err)
	}

	if rowsAffected == 0 {
		return wmodels.RowsAffectedResponse{}, webapp.NotFound("vehicleGroup not found", map[string]any{
			"id": input.Keys.ID,
		})
	}

	if input.Input.Model != nil && (
		input.Input.IsPresent("is_active") ||
			input.Input.IsPresent("article_num") ||
			input.Input.IsPresent("name_cache")) {
		if err := syncProductOffersForVehicleGroup(ctx, s.DB, input.Keys.ID); err != nil {
			return wmodels.RowsAffectedResponse{}, err
		}
	}

	return wmodels.RowsAffectedResponse{
		RowsAffected: rowsAffected,
	}, nil
}

func (s *VehicleGroupService) Delete(ctx context.Context, id int) (wmodels.RowsAffectedResponse, error) {
	if s.Session == nil {
		return wmodels.RowsAffectedResponse{}, apperrors.SessionRequired()
	}
	if err := s.requireDB(); err != nil {
		return wmodels.RowsAffectedResponse{}, err
	}
	if id <= 0 {
		return wmodels.RowsAffectedResponse{}, webapp.BadRequest("vehicleGroup id is required", nil)
	}

	rowsAffected, err := webapp.DeleteModel(
		ctx,
		s.DB,
		[]types.DBModel{models.VehicleGroupKey{ID: id}},
		nil,
	)
	if err != nil {
		return wmodels.RowsAffectedResponse{}, fmt.Errorf("delete vehicleGroup %d: %w", id, err)
	}
	if rowsAffected == 0 {
		return wmodels.RowsAffectedResponse{}, webapp.NotFound("vehicleGroup not found", map[string]any{"id": id})
	}

	return wmodels.RowsAffectedResponse{RowsAffected: rowsAffected}, nil
}

func (s *VehicleGroupService) Detail(ctx context.Context, id int) (*models.VehicleGroup, error) {
	if s.Session == nil {
		return nil, apperrors.SessionRequired()
	}
	if err := s.requireDB(); err != nil {
		return nil, err
	}
	if id <= 0 {
		return nil, webapp.BadRequest("vehicleGroup id is required", nil)
	}

	result, err := webapp.FetchModel(ctx, s.DB, models.VehicleGroupKey{ID: id}, &models.VehicleGroup{})
	if err != nil {
		if errors.Is(err, ds.ErrNoRows) || errors.Is(err, pgx.ErrNoRows) {
			return nil, webapp.NotFound("vehicleGroup not found", map[string]any{"id": id})
		}
		return nil, fmt.Errorf("fetch vehicleGroup %d: %w", id, err)
	}

	return result, nil
}

func (s *VehicleGroupService) List(ctx context.Context, params modelbind.CollectionParams) (wmodels.CollectionResponse[*models.VehicleGroupList], error) {
	if s.Session == nil {
		return wmodels.CollectionResponse[*models.VehicleGroupList]{}, apperrors.SessionRequired()
	}
	if err := s.requireDB(); err != nil {
		return wmodels.CollectionResponse[*models.VehicleGroupList]{}, err
	}

	rows, total, err := webapp.FetchCollectionModel(ctx, s.DB, &models.VehicleGroupList{}, params)
	if err != nil {
		return wmodels.CollectionResponse[*models.VehicleGroupList]{}, fmt.Errorf("fetch vehicleGroup collection: %w", err)
	}

	return wmodels.CollectionResponse[*models.VehicleGroupList]{
		Rows: rows,
		Agg:  total,
	}, nil
}

func (s *VehicleGroupService) requireDB() error {
	if s.DB == nil {
		return webapp.Internal("database is not initialized", nil)
	}

	return nil
}

func vehicleGroupDescrType(value models.VehicleGenerationDescrType) string {
	if value == "" {
		return models.VehicleGenerationDescrTypeCode.String()
	}

	return value.String()
}

func validateVehicleGroupCreateInput(input models.VehicleGroupCreateInput) error {
	if input.VehicleModelID <= 0 {
		return webapp.BadRequest("vehicleGroup vehicle_model_id is required", nil)
	}
	if input.ArticleNum == "" {
		return webapp.BadRequest("vehicleGroup article_num is required", nil)
	}
	if input.GenerationNum == nil && input.GenerationCode == nil {
		return webapp.BadRequest("vehicleGroup generation_num or generation_code is required", nil)
	}
	if input.GenerationDescrType == "" {
		input.GenerationDescrType = models.VehicleGenerationDescrTypeCode
	}
	if !input.GenerationDescrType.IsValid() {
		return webapp.BadRequest("vehicleGroup generation_descr_type must be code or num", nil)
	}
	if input.BaseVariant == nil {
		return webapp.BadRequest("vehicleGroup base_variant is required", nil)
	}
	if input.BaseVariant.YearFrom <= 0 {
		return webapp.BadRequest("vehicleGroup base_variant.year_from is required", nil)
	}
	if input.BaseVariant.YearTo != nil && *input.BaseVariant.YearTo < input.BaseVariant.YearFrom {
		return webapp.BadRequest("vehicleGroup base_variant.year_to must be greater than or equal to year_from", nil)
	}
	if input.BaseVariant.RestylingNum < 0 {
		return webapp.BadRequest("vehicleGroup base_variant.restyling_num must be greater than or equal to 0", nil)
	}

	return nil
}
