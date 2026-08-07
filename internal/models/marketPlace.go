package models

import (
	"time"

	"github.com/dronm/modelbind"
	wmodels "github.com/dronm/webapp/models"
)

const marketPlaceRelation = "public.marketplaces"

// MarketPlace is an object model for insert/update and collection/detail selects.
type MarketPlace struct {
	Code        string    `json:"code" required:"true" primaryKey:"true"`
	Name        string    `json:"name" required:"true"`
	Description string    `json:"description"`
	IsActive    bool      `json:"is_active" required:"true"`
	SortOrder   int       `json:"sort_order" required:"true"`
	CreatedAt   time.Time `json:"created_at"`
	UpdatedAt   time.Time `json:"updated_at"`
}

func (m MarketPlace) Relation() string {
	return marketPlaceRelation
}

func (m MarketPlace) CollectionAgg() any {
	return &wmodels.TotCount{TotCount: 0}
}

// MarketPlaceKey is used for detail/update/delete WHERE clauses.
type MarketPlaceKey struct {
	Code string `json:"code" primaryKey:"true" required:"true"`
}

func (m MarketPlaceKey) Relation() string {
	return marketPlaceRelation
}

type UpdateMarketPlaceRequest struct {
	Code  string
	Input modelbind.ModelInput[*MarketPlace]
}
