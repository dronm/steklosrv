package models

import (
	"time"

	"github.com/dronm/modelbind"
	wmodels "github.com/dronm/webapp/models"
)

const marketPlaceRelation = "public.marketplaces"

// MarketPlace is the writable marketplace table model.
type MarketPlace struct {
	Code                      string    `json:"code" required:"true" primaryKey:"true"`
	Name                      string    `json:"name" required:"true"`
	Description               string    `json:"description"`
	ProfitRateID              *int      `json:"profit_rate_id"`
	TitleMaxLength            *int      `json:"title_max_length" min:"1" max:"2147483647"`
	SupportsPostpayment       bool      `json:"supports_postpayment"`
	SupportsInstallments      bool      `json:"supports_installments"`
	SupportsWholesaleDiscount bool      `json:"supports_wholesale_discount"`
	SupportsFitting           bool      `json:"supports_fitting"`
	SupportsReturnGuarantee   bool      `json:"supports_return_guarantee"`
	SupportsPackaging         bool      `json:"supports_packaging"`
	SupportsGift              bool      `json:"supports_gift"`
	SupportsDelivery          bool      `json:"supports_delivery"`
	IsActive                  bool      `json:"is_active" required:"true"`
	SortOrder                 int       `json:"sort_order" required:"true"`
	CreatedAt                 time.Time `json:"created_at"`
	UpdatedAt                 time.Time `json:"updated_at"`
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
