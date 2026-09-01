package models

import (
	"github.com/dronm/modelbind"
	wmodels "github.com/dronm/webapp/models"
)

const cameraCalibrationResolutionRuleRelation = "public.camera_calibration_resolution_rules"
const cameraCalibrationResolutionRuleListRelation = "public.camera_calibration_resolution_rules_list"

// CameraCalibrationResolutionRule maps AGC calibration text and an optional
// vehicle brand to a camera_calibration catalogue value.
type CameraCalibrationResolutionRule struct {
	ID                      int     `json:"id" primaryKey:"true" srvCalc:"true"`
	CalibrationValueID      int     `json:"calibration_value_id" required:"true"`
	VehicleBrandID          *int    `json:"vehicle_brand_id"`
	VehicleBrandName        *string `json:"vehicle_brand_name"`
	AGCCalibrationSubstring string  `json:"agc_calibration_substring" required:"true"`
	Priority                int     `json:"priority" required:"true"`
	IsActive                bool    `json:"is_active" required:"true"`
}

func (m CameraCalibrationResolutionRule) Relation() string {
	return cameraCalibrationResolutionRuleRelation
}

func (m CameraCalibrationResolutionRule) CollectionAgg() any {
	return &wmodels.TotCount{TotCount: 0}
}

// CameraCalibrationResolutionRuleList enriches rule foreign keys for collection display.
type CameraCalibrationResolutionRuleList struct {
	ID                      int     `json:"id" primaryKey:"true" srvCalc:"true"`
	CalibrationValueID      int     `json:"calibration_value_id"`
	CalibrationValue        Ref     `json:"calibration_value"`
	VehicleBrandID          *int    `json:"vehicle_brand_id"`
	VehicleBrandName        *string `json:"vehicle_brand_name"`
	VehicleBrand            *Ref    `json:"vehicle_brand"`
	AGCCalibrationSubstring string  `json:"agc_calibration_substring"`
	Priority                int     `json:"priority"`
	IsActive                bool    `json:"is_active"`
}

func (m CameraCalibrationResolutionRuleList) Relation() string {
	return cameraCalibrationResolutionRuleListRelation
}

func (m CameraCalibrationResolutionRuleList) CollectionAgg() any {
	return &wmodels.TotCount{TotCount: 0}
}

type CameraCalibrationResolutionRuleKey struct {
	ID int `json:"id" primaryKey:"true" required:"true"`
}

func (m CameraCalibrationResolutionRuleKey) Relation() string {
	return cameraCalibrationResolutionRuleRelation
}

type UpdateCameraCalibrationResolutionRuleRequest struct {
	ID    int
	Input modelbind.ModelInput[*CameraCalibrationResolutionRule]
}
