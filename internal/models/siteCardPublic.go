package models

import "time"

// Public cards deliberately expose a separate contract without editing IDs,
// diagnostics, raw photos or template implementation details.
type PublicSiteCardVehicle struct {
	Name          string `json:"name"`
	CarName       string `json:"car_name"`
	RussianName   string `json:"russian_name"`
	YearFrom      int    `json:"year_from"`
	YearTo        *int   `json:"year_to"`
	RegionCode    string `json:"region_code"`
	RestylingNums []int  `json:"restyling_nums"`
	BodyTypeName  string `json:"body_type_name"`
}

type PublicSiteCardCoverage struct {
	RegionCode   string `json:"region_code"`
	RestylingNum int    `json:"restyling_num"`
	YearFrom     int    `json:"year_from"`
	YearTo       *int   `json:"year_to"`
	BodyTypeName string `json:"body_type_name"`
}

type PublicSiteCardOffer struct {
	Key            string                   `json:"key"`
	Article        string                   `json:"article"`
	BrandName      string                   `json:"brand_name"`
	BrandCode      string                   `json:"brand_code"`
	CoverageStatus string                   `json:"coverage_status"`
	Coverage       []PublicSiteCardCoverage `json:"coverage"`
}

type PublicSiteCardImage struct {
	ImageURL string `json:"image_url"`
	OfferKey string `json:"offer_key,omitempty"`
}

type PublicSiteCardText struct {
	OfferKey string `json:"offer_key"`
	Text     string `json:"text"`
}

type PublicSiteCardSection struct {
	Code          string                `json:"code"`
	Order         int                   `json:"order"`
	Label         string                `json:"label"`
	Type          string                `json:"type"`
	PageNumber    int                   `json:"page_number"`
	LayoutRow     int                   `json:"layout_row"`
	LayoutColumn  int                   `json:"layout_column"`
	LayoutColumns int                   `json:"layout_columns"`
	Text          string                `json:"text,omitempty"`
	Images        []PublicSiteCardImage `json:"images"`
	TextVariants  []PublicSiteCardText  `json:"text_variants"`
}

type PublicSiteCard struct {
	ContractVersion int                     `json:"contract_version"`
	ID              int                     `json:"id"`
	Slug            string                  `json:"slug"`
	Title           string                  `json:"title"`
	GlassKind       string                  `json:"glass_kind"`
	GlassCaption    string                  `json:"glass_caption"`
	UpdatedAt       time.Time               `json:"updated_at"`
	PublishedAt     time.Time               `json:"published_at"`
	Vehicle         PublicSiteCardVehicle   `json:"vehicle"`
	Offers          []PublicSiteCardOffer   `json:"offers"`
	Sections        []PublicSiteCardSection `json:"sections"`
}

type PublicSiteCardSummary struct {
	ID           int                   `json:"id"`
	Slug         string                `json:"slug"`
	Title        string                `json:"title"`
	GlassKind    string                `json:"glass_kind"`
	GlassCaption string                `json:"glass_caption"`
	UpdatedAt    time.Time             `json:"updated_at"`
	PublishedAt  time.Time             `json:"published_at"`
	Vehicle      PublicSiteCardVehicle `json:"vehicle"`
	MainImageURL string                `json:"main_image_url"`
}

type PublicSiteCardList struct {
	ContractVersion int                     `json:"contract_version"`
	Rows            []PublicSiteCardSummary `json:"rows"`
	Total           int                     `json:"total"`
	Limit           int                     `json:"limit"`
	Offset          int                     `json:"offset"`
}
