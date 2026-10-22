package models

import (
	"time"

	wmodels "github.com/dronm/webapp/models"
)

const marketPlaceListRelation = "public.marketplaces_list"

// MarketPlaceList is the collection projection without marketplace settings.
type MarketPlaceList struct {
	Code         string    `json:"code" primaryKey:"true"`
	Name         string    `json:"name"`
	Description  string    `json:"description"`
	ProfitRateID *int      `json:"profit_rate_id"`
	ProfitRate   *Ref      `json:"profit_rate"`
	IsActive     bool      `json:"is_active"`
	SortOrder    int       `json:"sort_order"`
	CreatedAt    time.Time `json:"created_at"`
	UpdatedAt    time.Time `json:"updated_at"`
}

func (m MarketPlaceList) Relation() string {
	return marketPlaceListRelation
}

func (m MarketPlaceList) CollectionAgg() any {
	return &wmodels.TotCount{TotCount: 0}
}
