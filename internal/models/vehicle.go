package models

import (
	"time"

	"github.com/dronm/modelbind"
	wmodels "github.com/dronm/webapp/models"
)

const vehicleRelation = "public.vehicles"

// Vehicle is the legacy vehicle row kept for compatibility with existing endpoints.
type Vehicle struct {
	ID         int            `json:"id" primaryKey:"true" srvCalc:"true"`
	Brand      map[string]any `json:"brand" required:"true"`
	Model      map[string]any `json:"model" required:"true"`
	Generation map[string]any `json:"generation" required:"true"`
	Region     map[string]any `json:"region"`
	Body       map[string]any `json:"body"`
	CommonName string         `json:"common_name" required:"true"`
	GroupName  map[string]any `json:"group_name"`
	IsActive   bool           `json:"is_active" required:"true"`
	CreatedAt  time.Time      `json:"created_at"`
	UpdatedAt  time.Time      `json:"updated_at"`
}

func (m Vehicle) Relation() string {
	return vehicleRelation
}

func (m Vehicle) CollectionAgg() any {
	return &wmodels.TotCount{TotCount: 0}
}

type VehicleKey struct {
	ID int `json:"id" primaryKey:"true" required:"true"`
}

func (m VehicleKey) Relation() string {
	return vehicleRelation
}

type UpdateVehicleRequest struct {
	ID    int
	Input modelbind.ModelInput[*Vehicle]
}
