package models

import (
	"time"

	wmodels "github.com/dronm/webapp/models"
)

const mediaAssetRelation = "public.media_assets"

// MediaAssetRecord is the persistent metadata for one stored image file.
type MediaAssetRecord struct {
	ID             string         `json:"id" primaryKey:"true"`
	Name           string         `json:"name" required:"true"`
	Description    string         `json:"description"`
	OriginalName   string         `json:"original_name"`
	StoredPath     string         `json:"stored_path"`
	PreviewPath    *string        `json:"preview_path"`
	ContentType    string         `json:"content_type"`
	SizeBytes      int64          `json:"size_bytes"`
	Width          *int           `json:"width"`
	Height         *int           `json:"height"`
	ChecksumSHA256 string         `json:"checksum_sha256"`
	Metadata       map[string]any `json:"metadata"`
	IsActive       bool           `json:"is_active" required:"true"`
	CreatedAt      time.Time      `json:"created_at"`
	UpdatedAt      time.Time      `json:"updated_at"`
}

func (m MediaAssetRecord) Relation() string {
	return mediaAssetRelation
}

func (m MediaAssetRecord) CollectionAgg() any {
	return &wmodels.TotCount{TotCount: 0}
}

// MediaAsset is the API representation enriched with public file URLs.
type MediaAsset struct {
	ID             string         `json:"id"`
	Name           string         `json:"name"`
	Description    string         `json:"description"`
	OriginalName   string         `json:"original_name"`
	StoredPath     string         `json:"stored_path"`
	StoredURL      string         `json:"stored_url"`
	PreviewPath    string         `json:"preview_path"`
	PreviewURL     string         `json:"preview_url"`
	ContentType    string         `json:"content_type"`
	SizeBytes      int64          `json:"size_bytes"`
	Width          *int           `json:"width"`
	Height         *int           `json:"height"`
	ChecksumSHA256 string         `json:"checksum_sha256"`
	Metadata       map[string]any `json:"metadata"`
	IsActive       bool           `json:"is_active"`
	CreatedAt      time.Time      `json:"created_at"`
	UpdatedAt      time.Time      `json:"updated_at"`
}

type MediaAssetKey struct {
	ID string `json:"id" primaryKey:"true" required:"true"`
}

func (m MediaAssetKey) Relation() string {
	return mediaAssetRelation
}

type MediaAssetPatch struct {
	Name        string `json:"name" required:"true"`
	Description string `json:"description"`
	IsActive   bool   `json:"is_active" required:"true"`
}

func (m MediaAssetPatch) Relation() string {
	return mediaAssetRelation
}
