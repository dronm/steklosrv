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

type VehicleBrandOriginalNumberFormatRuleService struct {
	DB      ds.Provider
	Session session.Session
	QueryID string
}

func NewVehicleBrandOriginalNumberFormatRuleService(ctx webapp.ServiceContext) any {
	return &VehicleBrandOriginalNumberFormatRuleService{DB: ctx.DB, Session: ctx.Session, QueryID: ctx.QueryID}
}

func RegisterVehicleBrandOriginalNumberFormatRuleService() {
	webapp.MustRegisterService("VehicleBrandOriginalNumberFormatRule", &VehicleBrandOriginalNumberFormatRuleService{}, NewVehicleBrandOriginalNumberFormatRuleService, webapp.WithCRUDNotifications())
}

func (s *VehicleBrandOriginalNumberFormatRuleService) Create(ctx context.Context, input modelbind.ModelInput[*models.VehicleBrandOriginalNumberFormatRule]) (map[string]any, error) {
	if err := s.require(); err != nil {
		return nil, err
	}
	if input.Model == nil {
		return nil, webapp.BadRequest("original number format rule input is required", nil)
	}
	if err := normalizeAndValidateOriginalNumberFormatRule(input.Model); err != nil {
		return nil, err
	}
	result, err := webapp.InsertModelInput(ctx, s.DB, input, nil)
	if err != nil {
		return nil, fmt.Errorf("insert original number format rule: %w", err)
	}
	return result, nil
}

func (s *VehicleBrandOriginalNumberFormatRuleService) Update(ctx context.Context, input webapp.UpdateByKeysInput[*models.VehicleBrandOriginalNumberFormatRuleKey, *models.VehicleBrandOriginalNumberFormatRule]) (wmodels.RowsAffectedResponse, error) {
	if err := s.require(); err != nil {
		return wmodels.RowsAffectedResponse{}, err
	}
	if input.Keys == nil || input.Keys.ID <= 0 {
		return wmodels.RowsAffectedResponse{}, webapp.BadRequest("original number format rule id is required", nil)
	}
	if input.Input.Model == nil {
		return wmodels.RowsAffectedResponse{}, webapp.BadRequest("original number format rule input is required", nil)
	}

	current, err := webapp.FetchModel(ctx, s.DB, models.VehicleBrandOriginalNumberFormatRuleKey{ID: input.Keys.ID}, &models.VehicleBrandOriginalNumberFormatRule{})
	if err != nil {
		if errors.Is(err, ds.ErrNoRows) {
			return wmodels.RowsAffectedResponse{}, webapp.NotFound("original number format rule not found", map[string]any{"id": input.Keys.ID})
		}
		return wmodels.RowsAffectedResponse{}, fmt.Errorf("fetch original number format rule %d: %w", input.Keys.ID, err)
	}
	merged := *current
	model := input.Input.Model
	if input.Input.IsPresent("vehicle_brand_id") {
		merged.VehicleBrandID = model.VehicleBrandID
	}
	if input.Input.IsPresent("match_pattern") {
		merged.MatchPattern = model.MatchPattern
	}
	if input.Input.IsPresent("replacement") {
		merged.Replacement = model.Replacement
	}
	if input.Input.IsPresent("priority") {
		merged.Priority = model.Priority
	}
	if input.Input.IsPresent("description") {
		merged.Description = model.Description
	}
	if input.Input.IsPresent("manual_only") {
		merged.ManualOnly = model.ManualOnly
	}
	if input.Input.IsPresent("is_active") {
		merged.IsActive = model.IsActive
	}
	if err := normalizeAndValidateOriginalNumberFormatRule(&merged); err != nil {
		return wmodels.RowsAffectedResponse{}, err
	}

	poolConn, connID, err := s.DB.GetPrimary(ctx)
	if err != nil {
		return wmodels.RowsAffectedResponse{}, fmt.Errorf("get primary connection for original number format rule %d: %w", input.Keys.ID, err)
	}
	defer s.DB.Release(poolConn, connID)
	tag, err := poolConn.Conn().Exec(ctx, `
		UPDATE public.vehicle_brand_original_number_format_rules
		SET vehicle_brand_id = $2,
			match_pattern = $3,
			replacement = $4,
			priority = $5,
			description = $6,
			manual_only = $7,
			is_active = $8
		WHERE id = $1
	`, input.Keys.ID, merged.VehicleBrandID, merged.MatchPattern, merged.Replacement, merged.Priority, merged.Description, merged.ManualOnly, merged.IsActive)
	if err != nil {
		return wmodels.RowsAffectedResponse{}, fmt.Errorf("update original number format rule %d: %w", input.Keys.ID, err)
	}
	if tag.RowsAffected() == 0 {
		return wmodels.RowsAffectedResponse{}, webapp.NotFound("original number format rule not found", map[string]any{"id": input.Keys.ID})
	}
	return wmodels.RowsAffectedResponse{RowsAffected: tag.RowsAffected()}, nil
}

func (s *VehicleBrandOriginalNumberFormatRuleService) Delete(ctx context.Context, id int) (wmodels.RowsAffectedResponse, error) {
	if err := s.require(); err != nil {
		return wmodels.RowsAffectedResponse{}, err
	}
	if id <= 0 {
		return wmodels.RowsAffectedResponse{}, webapp.BadRequest("original number format rule id is required", nil)
	}
	rows, err := webapp.DeleteModel(ctx, s.DB, []types.DBModel{models.VehicleBrandOriginalNumberFormatRuleKey{ID: id}}, nil)
	if err != nil {
		return wmodels.RowsAffectedResponse{}, fmt.Errorf("delete original number format rule %d: %w", id, err)
	}
	if rows == 0 {
		return wmodels.RowsAffectedResponse{}, webapp.NotFound("original number format rule not found", map[string]any{"id": id})
	}
	return wmodels.RowsAffectedResponse{RowsAffected: rows}, nil
}

func (s *VehicleBrandOriginalNumberFormatRuleService) Detail(ctx context.Context, id int) (*models.VehicleBrandOriginalNumberFormatRule, error) {
	if err := s.require(); err != nil {
		return nil, err
	}
	if id <= 0 {
		return nil, webapp.BadRequest("original number format rule id is required", nil)
	}
	result, err := webapp.FetchModel(ctx, s.DB, models.VehicleBrandOriginalNumberFormatRuleKey{ID: id}, &models.VehicleBrandOriginalNumberFormatRule{})
	if err != nil {
		if errors.Is(err, ds.ErrNoRows) {
			return nil, webapp.NotFound("original number format rule not found", map[string]any{"id": id})
		}
		return nil, fmt.Errorf("fetch original number format rule %d: %w", id, err)
	}
	return result, nil
}

func (s *VehicleBrandOriginalNumberFormatRuleService) List(ctx context.Context, params modelbind.CollectionParams) (wmodels.CollectionResponse[*models.VehicleBrandOriginalNumberFormatRuleList], error) {
	if err := s.require(); err != nil {
		return wmodels.CollectionResponse[*models.VehicleBrandOriginalNumberFormatRuleList]{}, err
	}
	rows, total, err := webapp.FetchCollectionModel(ctx, s.DB, &models.VehicleBrandOriginalNumberFormatRuleList{}, params)
	if err != nil {
		return wmodels.CollectionResponse[*models.VehicleBrandOriginalNumberFormatRuleList]{}, fmt.Errorf("fetch original number format rules: %w", err)
	}
	return wmodels.CollectionResponse[*models.VehicleBrandOriginalNumberFormatRuleList]{Rows: rows, Agg: total}, nil
}

func normalizeAndValidateOriginalNumberFormatRule(model *models.VehicleBrandOriginalNumberFormatRule) error {
	if model.VehicleBrandID <= 0 {
		return webapp.BadRequest("vehicle_brand_id is required", nil)
	}
	if model.Priority <= 0 {
		return webapp.BadRequest("priority must be positive", nil)
	}
	model.Description = strings.TrimSpace(model.Description)
	if model.ManualOnly {
		model.MatchPattern = nil
		model.Replacement = nil
		return nil
	}
	if model.MatchPattern == nil {
		return webapp.BadRequest("match_pattern is required for automatic formatting", nil)
	}
	pattern := strings.TrimSpace(*model.MatchPattern)
	if pattern == "" {
		return webapp.BadRequest("match_pattern is required for automatic formatting", nil)
	}
	if _, err := regexp.Compile(pattern); err != nil {
		return webapp.BadRequest("match_pattern is not a valid regular expression", map[string]any{"error": err.Error()})
	}
	model.MatchPattern = &pattern
	if model.Replacement == nil {
		return webapp.BadRequest("replacement is required for automatic formatting", nil)
	}
	replacement := strings.TrimSpace(*model.Replacement)
	if replacement == "" {
		return webapp.BadRequest("replacement is required for automatic formatting", nil)
	}
	model.Replacement = &replacement
	return nil
}

func (s *VehicleBrandOriginalNumberFormatRuleService) require() error {
	if s.Session == nil {
		return apperrors.SessionRequired()
	}
	if s.DB == nil {
		return webapp.Internal("database is not initialized", nil)
	}
	return nil
}
