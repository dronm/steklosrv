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

type CameraCalibrationResolutionRuleService struct {
	DB      ds.Provider
	Session session.Session
	QueryID string
}

func NewCameraCalibrationResolutionRuleService(ctx webapp.ServiceContext) any {
	return &CameraCalibrationResolutionRuleService{
		DB:      ctx.DB,
		Session: ctx.Session,
		QueryID: ctx.QueryID,
	}
}

func RegisterCameraCalibrationResolutionRuleService() {
	webapp.MustRegisterService(
		"CameraCalibrationResolutionRule",
		&CameraCalibrationResolutionRuleService{},
		NewCameraCalibrationResolutionRuleService,
		webapp.WithCRUDNotifications(),
	)
}

func (s *CameraCalibrationResolutionRuleService) Create(
	ctx context.Context,
	input modelbind.ModelInput[*models.CameraCalibrationResolutionRule],
) (map[string]any, error) {
	if err := s.requireSession(); err != nil {
		return nil, err
	}
	if err := s.requireDB(); err != nil {
		return nil, err
	}
	if input.Model == nil {
		return nil, webapp.BadRequest("camera calibration resolution rule input is required", nil)
	}
	if err := normalizeAndValidateCameraCalibrationResolutionRule(input.Model); err != nil {
		return nil, err
	}
	if err := s.validateCalibrationValue(ctx, input.Model.CalibrationValueID); err != nil {
		return nil, err
	}

	result, err := webapp.InsertModelInput(ctx, s.DB, input, nil)
	if err != nil {
		return nil, fmt.Errorf("insert camera calibration resolution rule: %w", err)
	}

	return result, nil
}

func (s *CameraCalibrationResolutionRuleService) Update(
	ctx context.Context,
	input webapp.UpdateByKeysInput[*models.CameraCalibrationResolutionRuleKey, *models.CameraCalibrationResolutionRule],
) (wmodels.RowsAffectedResponse, error) {
	if err := s.requireSession(); err != nil {
		return wmodels.RowsAffectedResponse{}, err
	}
	if err := s.requireDB(); err != nil {
		return wmodels.RowsAffectedResponse{}, err
	}
	if input.Keys == nil || input.Keys.ID <= 0 {
		return wmodels.RowsAffectedResponse{}, webapp.BadRequest("camera calibration resolution rule id is required", nil)
	}
	if input.Input.Model == nil {
		return wmodels.RowsAffectedResponse{}, webapp.BadRequest("camera calibration resolution rule input is required", nil)
	}

	if input.Input.IsPresent("calibration_value_id") {
		if input.Input.Model.CalibrationValueID <= 0 {
			return wmodels.RowsAffectedResponse{}, webapp.BadRequest("calibration_value_id is required", nil)
		}
		if err := s.validateCalibrationValue(ctx, input.Input.Model.CalibrationValueID); err != nil {
			return wmodels.RowsAffectedResponse{}, err
		}
	}
	if input.Input.IsPresent("agc_calibration_substring") {
		input.Input.Model.AGCCalibrationSubstring = strings.TrimSpace(input.Input.Model.AGCCalibrationSubstring)
		if input.Input.Model.AGCCalibrationSubstring == "" {
			return wmodels.RowsAffectedResponse{}, webapp.BadRequest("agc_calibration_substring is required", nil)
		}
	}
	if input.Input.IsPresent("vehicle_brand_id") &&
		input.Input.Model.VehicleBrandID != nil &&
		*input.Input.Model.VehicleBrandID <= 0 {
		return wmodels.RowsAffectedResponse{}, webapp.BadRequest("vehicle_brand_id must be positive", nil)
	}
	if input.Input.IsPresent("vehicle_brand_name") && input.Input.Model.VehicleBrandName != nil {
		brandName := strings.TrimSpace(*input.Input.Model.VehicleBrandName)
		if brandName == "" {
			input.Input.Model.VehicleBrandName = nil
		} else {
			input.Input.Model.VehicleBrandName = &brandName
		}
	}
	if input.Input.IsPresent("priority") && input.Input.Model.Priority <= 0 {
		return wmodels.RowsAffectedResponse{}, webapp.BadRequest("priority must be positive", nil)
	}

	rowsAffected, err := webapp.UpdateModelInput(ctx, s.DB, input.Keys, input.Input, nil)
	if err != nil {
		return wmodels.RowsAffectedResponse{}, fmt.Errorf(
			"update camera calibration resolution rule %d: %w",
			input.Keys.ID,
			err,
		)
	}
	if rowsAffected == 0 {
		return wmodels.RowsAffectedResponse{}, webapp.NotFound(
			"camera calibration resolution rule not found",
			map[string]any{"id": input.Keys.ID},
		)
	}

	return wmodels.RowsAffectedResponse{RowsAffected: rowsAffected}, nil
}

func (s *CameraCalibrationResolutionRuleService) Delete(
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
		return wmodels.RowsAffectedResponse{}, webapp.BadRequest("camera calibration resolution rule id is required", nil)
	}

	rowsAffected, err := webapp.DeleteModel(
		ctx,
		s.DB,
		[]types.DBModel{models.CameraCalibrationResolutionRuleKey{ID: id}},
		nil,
	)
	if err != nil {
		return wmodels.RowsAffectedResponse{}, fmt.Errorf("delete camera calibration resolution rule %d: %w", id, err)
	}
	if rowsAffected == 0 {
		return wmodels.RowsAffectedResponse{}, webapp.NotFound(
			"camera calibration resolution rule not found",
			map[string]any{"id": id},
		)
	}

	return wmodels.RowsAffectedResponse{RowsAffected: rowsAffected}, nil
}

func (s *CameraCalibrationResolutionRuleService) Detail(
	ctx context.Context,
	id int,
) (*models.CameraCalibrationResolutionRule, error) {
	if err := s.requireSession(); err != nil {
		return nil, err
	}
	if err := s.requireDB(); err != nil {
		return nil, err
	}
	if id <= 0 {
		return nil, webapp.BadRequest("camera calibration resolution rule id is required", nil)
	}

	result, err := webapp.FetchModel(
		ctx,
		s.DB,
		models.CameraCalibrationResolutionRuleKey{ID: id},
		&models.CameraCalibrationResolutionRule{},
	)
	if err != nil {
		if errors.Is(err, ds.ErrNoRows) {
			return nil, webapp.NotFound("camera calibration resolution rule not found", map[string]any{"id": id})
		}
		return nil, fmt.Errorf("fetch camera calibration resolution rule %d: %w", id, err)
	}

	return result, nil
}

func (s *CameraCalibrationResolutionRuleService) List(
	ctx context.Context,
	params modelbind.CollectionParams,
) (wmodels.CollectionResponse[*models.CameraCalibrationResolutionRuleList], error) {
	if err := s.requireSession(); err != nil {
		return wmodels.CollectionResponse[*models.CameraCalibrationResolutionRuleList]{}, err
	}
	if err := s.requireDB(); err != nil {
		return wmodels.CollectionResponse[*models.CameraCalibrationResolutionRuleList]{}, err
	}

	rows, total, err := webapp.FetchCollectionModel(
		ctx,
		s.DB,
		&models.CameraCalibrationResolutionRuleList{},
		params,
	)
	if err != nil {
		return wmodels.CollectionResponse[*models.CameraCalibrationResolutionRuleList]{}, fmt.Errorf(
			"fetch camera calibration resolution rule collection: %w",
			err,
		)
	}

	return wmodels.CollectionResponse[*models.CameraCalibrationResolutionRuleList]{
		Rows: rows,
		Agg:  total,
	}, nil
}

func normalizeAndValidateCameraCalibrationResolutionRule(
	model *models.CameraCalibrationResolutionRule,
) error {
	if model.CalibrationValueID <= 0 {
		return webapp.BadRequest("calibration_value_id is required", nil)
	}
	model.AGCCalibrationSubstring = strings.TrimSpace(model.AGCCalibrationSubstring)
	if model.AGCCalibrationSubstring == "" {
		return webapp.BadRequest("agc_calibration_substring is required", nil)
	}
	if model.VehicleBrandID != nil && *model.VehicleBrandID <= 0 {
		return webapp.BadRequest("vehicle_brand_id must be positive", nil)
	}
	if model.VehicleBrandName != nil {
		brandName := strings.TrimSpace(*model.VehicleBrandName)
		if brandName == "" {
			model.VehicleBrandName = nil
		} else {
			model.VehicleBrandName = &brandName
		}
	}
	if model.Priority <= 0 {
		return webapp.BadRequest("priority must be positive", nil)
	}

	return nil
}

func (s *CameraCalibrationResolutionRuleService) validateCalibrationValue(
	ctx context.Context,
	id int,
) error {
	poolConn, connID, err := s.DB.GetPrimary(ctx)
	if err != nil {
		return fmt.Errorf("get primary connection for camera calibration value %d: %w", id, err)
	}
	defer s.DB.Release(poolConn, connID)

	var parameterCode string
	if err := poolConn.Conn().QueryRow(
		ctx,
		`SELECT parameter_code FROM public.glass_feature_parameter_values WHERE id = $1`,
		id,
	).Scan(&parameterCode); err != nil {
		if errors.Is(err, ds.ErrNoRows) {
			return webapp.BadRequest("calibration_value_id was not found", map[string]any{"id": id})
		}
		return fmt.Errorf("validate camera calibration value %d: %w", id, err)
	}
	if parameterCode != "camera_calibration" {
		return webapp.BadRequest(
			"calibration_value_id must reference camera_calibration",
			map[string]any{"id": id, "parameter_code": parameterCode},
		)
	}

	return nil
}

func (s *CameraCalibrationResolutionRuleService) requireSession() error {
	if s.Session == nil {
		return apperrors.SessionRequired()
	}
	return nil
}

func (s *CameraCalibrationResolutionRuleService) requireDB() error {
	if s.DB == nil {
		return webapp.Internal("database is not initialized", nil)
	}
	return nil
}
