package models

import "time"

// SavedSiteCard is the permanent identity and sole stored content metadata of
// one generated Photos variant. IsActive is independent of publication status.
type SavedSiteCard struct {
	ID              int        `json:"id"`
	Slug            string     `json:"slug"`
	Title           string     `json:"title"`
	VehicleGroupID  int        `json:"vehicle_group_id"`
	GlassKind       string     `json:"glass_kind"`
	PhotoVariantID  int        `json:"photo_variant_id"`
	IsActive        bool       `json:"is_active"`
	ContractVersion int        `json:"contract_version"`
	GeneratedAt     time.Time  `json:"generated_at"`
	ContentHash     string     `json:"content_hash"`
	CreatedAt       time.Time  `json:"created_at"`
	UpdatedAt       time.Time  `json:"updated_at"`
	IsPublished     bool       `json:"is_published"`
	PublishedAt     *time.Time `json:"published_at"`
	UnpublishedAt   *time.Time `json:"unpublished_at"`
	SourceStatus    string     `json:"source_status"`
	SourceCheckedAt *time.Time `json:"source_checked_at"`
}

// Content uses the preview contract and contains exactly one card.
type SavedSiteCardDetail struct {
	Card    SavedSiteCard   `json:"card"`
	Content SiteCardPreview `json:"content"`
}

type SavedSiteCardList struct {
	Rows  []SavedSiteCard `json:"rows"`
	Total int             `json:"total"`
}

type SaveSiteCardsResult struct {
	Cards          []SavedSiteCard `json:"cards"`
	CreatedCount   int             `json:"created_count"`
	UpdatedCount   int             `json:"updated_count"`
	UnchangedCount int             `json:"unchanged_count"`
}
