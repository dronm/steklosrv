package models

import (
	"github.com/dronm/modelbind"
	wmodels "github.com/dronm/webapp/models"
)

const popularityTypeRelation = "public.popularity_types"

// PopularityType is an object model for insert/update and collection/detail selects.
type PopularityType struct {
	ID        int    `json:"id" primaryKey:"true" srvCalc:"true"`
	Code      int    `json:"code" required:"true"`
	Name      string `json:"name" required:"true"`
	ItemCount *int   `json:"item_count"`
}

func (m PopularityType) Relation() string {
	return popularityTypeRelation
}

func (m PopularityType) CollectionAgg() any {
	return &wmodels.TotCount{TotCount: 0}
}

// PopularityTypeKey is used for detail/update/delete WHERE clauses.
type PopularityTypeKey struct {
	ID int `json:"id" primaryKey:"true" required:"true"`
}

func (m PopularityTypeKey) Relation() string {
	return popularityTypeRelation
}

type UpdatePopularityTypeRequest struct {
	ID    int
	Input modelbind.ModelInput[*PopularityType]
}
