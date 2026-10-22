package models

import "time"

const marketPlaceDetailRelation = "public.marketplaces_detail"

// MarketPlaceDetail is the detail projection including marketplace settings.
type MarketPlaceDetail struct {
	Code                      string    `json:"code" primaryKey:"true"`
	Name                      string    `json:"name"`
	Description               string    `json:"description"`
	ProfitRateID              *int      `json:"profit_rate_id"`
	ProfitRate                *Ref      `json:"profit_rate"`
	TitleMaxLength            *int      `json:"title_max_length"`
	SupportsPostpayment       bool      `json:"supports_postpayment"`
	SupportsInstallments      bool      `json:"supports_installments"`
	SupportsWholesaleDiscount bool      `json:"supports_wholesale_discount"`
	SupportsFitting           bool      `json:"supports_fitting"`
	SupportsReturnGuarantee   bool      `json:"supports_return_guarantee"`
	SupportsPackaging         bool      `json:"supports_packaging"`
	SupportsGift              bool      `json:"supports_gift"`
	SupportsDelivery          bool      `json:"supports_delivery"`
	IsActive                  bool      `json:"is_active"`
	SortOrder                 int       `json:"sort_order"`
	CreatedAt                 time.Time `json:"created_at"`
	UpdatedAt                 time.Time `json:"updated_at"`
}

func (m MarketPlaceDetail) Relation() string {
	return marketPlaceDetailRelation
}
