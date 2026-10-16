package models

import (
	"time"

	"github.com/dronm/modelbind"
	wmodels "github.com/dronm/webapp/models"
)

const vehicleBodyTypeRelation = "public.vehicle_body_types"

// VehicleBodyType is an object model for insert/update and collection/detail selects.
type VehicleBodyType struct {
	ID          int       `json:"id" primaryKey:"true" srvCalc:"true"`
	Name        string    `json:"name" required:"true"`
	ArticleCode *string   `json:"article_code"`
	Title       *string   `json:"title"`
	Description *string   `json:"description"`
	IsActive    bool      `json:"is_active" required:"true"`
	CreatedAt   time.Time `json:"created_at"`
	UpdatedAt   time.Time `json:"updated_at"`
}

func (m VehicleBodyType) Relation() string {
	return vehicleBodyTypeRelation
}

func (m VehicleBodyType) CollectionAgg() any {
	return &wmodels.TotCount{TotCount: 0}
}

// VehicleBodyTypeKey is used for detail/update/delete WHERE clauses.
type VehicleBodyTypeKey struct {
	ID int `json:"id" primaryKey:"true" required:"true"`
}

func (m VehicleBodyTypeKey) Relation() string {
	return vehicleBodyTypeRelation
}

type UpdateVehicleBodyTypeRequest struct {
	ID    int
	Input modelbind.ModelInput[*VehicleBodyType]
}
