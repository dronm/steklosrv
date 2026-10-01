package models

import (
	"time"

	wmodels "github.com/dronm/webapp/models"
)

const (
	mediaBankEntryRelation     = "public.media_bank_entries"
	mediaBankEntryListRelation = "public.media_bank_entries_list"
)

// MediaBankEntryCreate contains only client-writable fields for insertion.
type MediaBankEntryCreate struct {
	Code                     string  `json:"code" primaryKey:"true" required:"true"`
	Name                     string  `json:"name" required:"true"`
	Description              string  `json:"description"`
	MediaBankEntryCategoryID int     `json:"media_bank_entry_category_id" required:"true"`
	MediaAssetID             string  `json:"media_asset_id" required:"true"`
	SubjectYear              *int    `json:"subject_year"`
	LayoutOrientation        *string `json:"layout_orientation"`
	FormatLabel              string  `json:"format_label"`
	IsActive                 bool    `json:"is_active" required:"true"`
}

func (m MediaBankEntryCreate) Relation() string {
	return mediaBankEntryRelation
}

// MediaBankEntry identifies one curated photo by its permanent semantic code.
type MediaBankEntry struct {
	Code                     string    `json:"code" primaryKey:"true" required:"true"`
	Name                     string    `json:"name" required:"true"`
	Description              string    `json:"description"`
	MediaBankEntryCategoryID int       `json:"media_bank_entry_category_id" required:"true"`
	MediaAssetID             string    `json:"media_asset_id" required:"true"`
	SubjectYear              *int      `json:"subject_year"`
	LayoutOrientation        *string   `json:"layout_orientation"`
	FormatLabel              string    `json:"format_label"`
	IsActive                 bool      `json:"is_active" required:"true"`
	CreatedAt                time.Time `json:"created_at"`
	UpdatedAt                time.Time `json:"updated_at"`
}

func (m MediaBankEntry) Relation() string {
	return mediaBankEntryRelation
}

// MediaBankEntryPatch accepts code only to report an explicit validation error.
type MediaBankEntryPatch struct {
	Code                     *string `json:"code"`
	Name                     string  `json:"name" required:"true"`
	Description              string  `json:"description"`
	MediaBankEntryCategoryID int     `json:"media_bank_entry_category_id" required:"true"`
	MediaAssetID             string  `json:"media_asset_id" required:"true"`
	SubjectYear              *int    `json:"subject_year"`
	LayoutOrientation        *string `json:"layout_orientation"`
	FormatLabel              string  `json:"format_label"`
	IsActive                 bool    `json:"is_active" required:"true"`
}

func (m MediaBankEntryPatch) Relation() string {
	return mediaBankEntryRelation
}

type MediaBankEntryKey struct {
	Code string `json:"code" primaryKey:"true" required:"true"`
}

func (m MediaBankEntryKey) Relation() string {
	return mediaBankEntryRelation
}

type MediaBankEntryList struct {
	Code                     string    `json:"code" primaryKey:"true"`
	Name                     string    `json:"name"`
	Description              string    `json:"description"`
	CategoryCode             string    `json:"category_code"`
	CategoryName             string    `json:"category_name"`
	MediaBankEntryCategoryID int       `json:"media_bank_entry_category_id"`
	MediaAssetID             string    `json:"media_asset_id"`
	SubjectYear              *int      `json:"subject_year"`
	LayoutOrientation        *string   `json:"layout_orientation"`
	FormatLabel              string    `json:"format_label"`
	IsActive                 bool      `json:"is_active"`
	CreatedAt                time.Time `json:"created_at"`
	UpdatedAt                time.Time `json:"updated_at"`
	MediaAssetName           string    `json:"media_asset_name"`
	OriginalName             string    `json:"original_name"`
	PreviewPath              *string   `json:"preview_path"`
	StoredPath               string    `json:"stored_path"`
	ContentType              string    `json:"content_type"`
	Width                    *int      `json:"width"`
	Height                   *int      `json:"height"`
	MediaAssetIsActive       bool      `json:"media_asset_is_active"`
	SearchColumn             string    `json:"-" f:"search_column"`
}

func (m MediaBankEntryList) Relation() string {
	return mediaBankEntryListRelation
}

func (m MediaBankEntryList) CollectionAgg() any {
	return &wmodels.TotCount{TotCount: 0}
}

type MediaBankEntryListKey struct {
	Code string `json:"code" primaryKey:"true" required:"true"`
}

func (m MediaBankEntryListKey) Relation() string {
	return mediaBankEntryListRelation
}

// MediaBankEntryResponse exposes public URLs without internal storage paths.
type MediaBankEntryResponse struct {
	Code                     string    `json:"code"`
	Name                     string    `json:"name"`
	Description              string    `json:"description"`
	CategoryCode             string    `json:"category_code"`
	CategoryName             string    `json:"category_name"`
	MediaBankEntryCategoryID int       `json:"media_bank_entry_category_id"`
	MediaAssetID             string    `json:"media_asset_id"`
	SubjectYear              *int      `json:"subject_year"`
	LayoutOrientation        *string   `json:"layout_orientation"`
	FormatLabel              string    `json:"format_label"`
	IsActive                 bool      `json:"is_active"`
	CreatedAt                time.Time `json:"created_at"`
	UpdatedAt                time.Time `json:"updated_at"`
	MediaAssetName           string    `json:"media_asset_name"`
	OriginalName             string    `json:"original_name"`
	StoredURL                string    `json:"stored_url"`
	PreviewURL               string    `json:"preview_url"`
	ContentType              string    `json:"content_type"`
	Width                    *int      `json:"width"`
	Height                   *int      `json:"height"`
	MediaAssetIsActive       bool      `json:"media_asset_is_active"`
}
