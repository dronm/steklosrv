package models

import (
	"time"

	wmodels "github.com/dronm/webapp/models"
)

const productOfferRelation = "public.product_offers"
const productOfferListRelation = "public.product_offers_list"

// ProductOffer is a marketplace-independent product card. It is created by
// the distribution workflow for one effective product/vehicle-group binding.
type ProductOffer struct {
	ID                    int        `json:"id" primaryKey:"true" srvCalc:"true"`
	ProductVehicleGroupID int        `json:"product_vehicle_group_id" srvCalc:"true"`
	SellerArticleNum      string     `json:"seller_article_num" srvCalc:"true"`
	Title                 string     `json:"title"`
	Description           string     `json:"description"`
	MediaSetID            *int       `json:"media_set_id"`
	IsActive              bool       `json:"is_active"`
	GenerationState       string     `json:"generation_state"`
	GenerationError       *string    `json:"generation_error"`
	GeneratedAt           *time.Time `json:"generated_at"`
	GenerationAttempts    int        `json:"generation_attempts"`
	CreatedAt             time.Time  `json:"created_at"`
	UpdatedAt             time.Time  `json:"updated_at"`
}

func (m ProductOffer) Relation() string {
	return productOfferRelation
}

type ProductOfferKey struct {
	ID int `json:"id" primaryKey:"true" required:"true"`
}

func (m ProductOfferKey) Relation() string {
	return productOfferRelation
}

// ProductOfferUpdate contains only user-editable offer fields. The binding and
// seller article are owned by the distribution workflow.
type ProductOfferUpdate struct {
	Title       string `json:"title"`
	Description string `json:"description"`
	MediaSetID  *int   `json:"media_set_id"`
	IsActive    bool   `json:"is_active"`
}

func (m ProductOfferUpdate) Relation() string {
	return productOfferRelation
}

type ProductOfferList struct {
	ID                    int        `json:"id" primaryKey:"true" srvCalc:"true"`
	ProductVehicleGroupID int        `json:"product_vehicle_group_id"`
	ProductID             int        `json:"product_id"`
	VehicleGroupID        int        `json:"vehicle_group_id"`
	SellerArticleNum      string     `json:"seller_article_num"`
	Title                 string     `json:"title"`
	Description           string     `json:"description"`
	MediaSetID            *int       `json:"media_set_id"`
	Product               Ref        `json:"product"`
	VehicleGroup          Ref        `json:"vehicle_group"`
	MediaSet              *Ref       `json:"media_set"`
	IsActive              bool       `json:"is_active"`
	GenerationState       string     `json:"generation_state"`
	GenerationError       *string    `json:"generation_error"`
	GeneratedAt           *time.Time `json:"generated_at"`
	GenerationAttempts    int        `json:"generation_attempts"`
	CreatedAt             time.Time  `json:"created_at"`
	UpdatedAt             time.Time  `json:"updated_at"`
	SearchColumn          string     `json:"-" f:"search_column"`
}

func (m ProductOfferList) Relation() string {
	return productOfferListRelation
}

func (m ProductOfferList) CollectionAgg() any {
	return &wmodels.TotCount{TotCount: 0}
}

type ProductOfferGenerateResult struct {
	ProductOfferID int `json:"product_offer_id"`
	DraftCount     int `json:"draft_count"`
}

type ProductOfferMarketplaceDraft struct {
	ID                   int       `json:"id"`
	ProductOfferID       int       `json:"product_offer_id"`
	CardTemplateID       int       `json:"card_template_id"`
	CardTemplateRevision int64     `json:"card_template_revision"`
	MarketplaceCode      string    `json:"marketplace_code"`
	Title                string    `json:"title"`
	Description          string    `json:"description"`
	IsCurrent            bool      `json:"is_current"`
	CreatedAt            time.Time `json:"created_at"`
	UpdatedAt            time.Time `json:"updated_at"`
}
