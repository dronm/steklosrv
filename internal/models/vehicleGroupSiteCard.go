package models

import "time"

// SiteCardPreview is a read-only contract for the future Nuxt publication feed.
// Previewing reconciles Photos variants but never publishes or changes offers.
type SiteCardPreview struct {
	ContractVersion int                  `json:"contract_version"`
	MarketplaceCode string               `json:"marketplace_code"`
	VehicleGroupID  int                  `json:"vehicle_group_id"`
	GlassKind       string               `json:"glass_kind"`
	GeneratedAt     time.Time            `json:"generated_at"`
	Cards           []SiteCard           `json:"cards"`
	Diagnostics     []SiteCardDiagnostic `json:"diagnostics"`
}

type SiteCard struct {
	Key            string                   `json:"key"`
	VehicleGroupID int                      `json:"vehicle_group_id"`
	GlassKind      string                   `json:"glass_kind"`
	GlassCaption   string                   `json:"glass_caption"`
	Title          string                   `json:"title,omitempty"`
	Vehicle        VehicleGroupPhotoVehicle `json:"vehicle"`
	Coverage       []SiteCardCoverageTarget `json:"coverage"`
	Offers         []SiteCardOffer          `json:"offers"`
	Sections       []SiteCardSection        `json:"sections"`
	Diagnostics    []SiteCardDiagnostic     `json:"diagnostics"`
}

// Exact source intervals prevent a product covering part of a merged Photos
// range from being presented as fitting every year, body and restyling.
type SiteCardCoverageTarget struct {
	BodyID       *int   `json:"body_id"`
	SubgroupID   int    `json:"subgroup_id"`
	RegionCode   string `json:"region_code"`
	RestylingNum int    `json:"restyling_num"`
	YearFrom     int    `json:"year_from"`
	YearTo       *int   `json:"year_to"`
	BodyTypeID   *int   `json:"body_type_id"`
	BodyTypeName string `json:"body_type_name"`
}

type SiteCardOffer struct {
	BindingID      int                      `json:"binding_id"`
	ProductOfferID *int                     `json:"product_offer_id"`
	ProductID      int                      `json:"product_id"`
	Article        string                   `json:"article"`
	BrandName      string                   `json:"brand_name"`
	BrandCode      string                   `json:"brand_code"`
	IsActive       bool                     `json:"is_active"`
	OfferIsActive  *bool                    `json:"offer_is_active"`
	CoverageStatus string                   `json:"coverage_status"`
	Coverage       []SiteCardCoverageTarget `json:"coverage"`
	Texts          []SiteCardOfferText      `json:"texts"`
	Diagnostics    []SiteCardDiagnostic     `json:"diagnostics"`
}

type SiteCardOfferText struct {
	CardTemplateID       int                 `json:"card_template_id"`
	CardTemplateRevision int64               `json:"card_template_revision"`
	TemplateCode         string              `json:"template_code"`
	Status               string              `json:"status"`
	Message              string              `json:"message"`
	Blocks               []SiteCardTextBlock `json:"blocks"`
}

type SiteCardTextBlock struct {
	ID              int    `json:"id"`
	Code            string `json:"code"`
	OutputField     string `json:"output_field"`
	SortOrder       int    `json:"sort_order"`
	SeparatorBefore string `json:"separator_before"`
	Text            string `json:"text"`
}

type SiteCardSection struct {
	Code          string                `json:"code"`
	Order         int                   `json:"order"`
	Label         string                `json:"label"`
	Type          string                `json:"type"`
	Source        string                `json:"source"`
	Status        string                `json:"status"`
	PageNumber    int                   `json:"page_number"`
	LayoutRow     int                   `json:"layout_row"`
	LayoutColumn  int                   `json:"layout_column"`
	LayoutColumns int                   `json:"layout_columns"`
	WorksheetCell string                `json:"worksheet_cell"`
	Text          string                `json:"text,omitempty"`
	Images        []SiteCardImage       `json:"images"`
	TextVariants  []SiteCardSectionText `json:"text_variants"`
	Messages      []string              `json:"messages"`
}

type SiteCardImage struct {
	MediaAssetID  string     `json:"media_asset_id"`
	ImageURL      string     `json:"image_url"`
	SourceScope   string     `json:"source_scope"`
	Slot          string     `json:"slot"`
	BindingID     *int       `json:"binding_id"`
	GeneratedAt   *time.Time `json:"generated_at"`
	NeedsReview   bool       `json:"needs_review"`
	ReviewReasons []string   `json:"review_reasons"`
}

type SiteCardSectionText struct {
	BindingID            int    `json:"binding_id"`
	ProductOfferID       *int   `json:"product_offer_id"`
	ProductID            int    `json:"product_id"`
	CardTemplateID       int    `json:"card_template_id"`
	CardTemplateRevision int64  `json:"card_template_revision"`
	BlockCode            string `json:"block_code"`
	Text                 string `json:"text"`
}

type SiteCardDiagnostic struct {
	Code    string `json:"code"`
	Message string `json:"message"`
}
