package models

import wmodels "github.com/dronm/webapp/models"

const (
	mediaSetItemRelation     = "public.media_set_items"
	mediaSetItemListRelation = "public.media_set_items_list"
)

type MediaSetItem struct {
	MediaSetID   int    `json:"media_set_id" primaryKey:"true" required:"true"`
	MediaAssetID string `json:"media_asset_id" primaryKey:"true" required:"true"`
	SortOrder    int    `json:"sort_order" required:"true"`
}

func (m MediaSetItem) Relation() string {
	return mediaSetItemRelation
}

type MediaSetItemKey struct {
	MediaSetID   int    `json:"media_set_id" primaryKey:"true" required:"true"`
	MediaAssetID string `json:"media_asset_id" primaryKey:"true" required:"true"`
}

func (m MediaSetItemKey) Relation() string {
	return mediaSetItemRelation
}

type MediaSetItemListKey struct {
	MediaSetID   int    `json:"media_set_id" primaryKey:"true" required:"true"`
	MediaAssetID string `json:"media_asset_id" primaryKey:"true" required:"true"`
}

func (m MediaSetItemListKey) Relation() string {
	return mediaSetItemListRelation
}

type MediaSetItemList struct {
	MediaSetID         int     `json:"media_set_id" primaryKey:"true"`
	MediaAssetID       string  `json:"media_asset_id" primaryKey:"true"`
	SortOrder          int     `json:"sort_order"`
	MediaAssetName     string  `json:"media_asset_name"`
	OriginalName       string  `json:"original_name"`
	PreviewPath        *string `json:"preview_path"`
	StoredPath         string  `json:"stored_path"`
	ContentType        string  `json:"content_type"`
	Width              *int    `json:"width"`
	Height             *int    `json:"height"`
	MediaAssetIsActive bool    `json:"media_asset_is_active"`
}

func (m MediaSetItemList) Relation() string {
	return mediaSetItemListRelation
}

func (m MediaSetItemList) CollectionAgg() any {
	return &wmodels.TotCount{TotCount: 0}
}

type MediaSetItemResponse struct {
	MediaSetID         int    `json:"media_set_id"`
	MediaAssetID       string `json:"media_asset_id"`
	SortOrder          int    `json:"sort_order"`
	MediaAssetName     string `json:"media_asset_name"`
	OriginalName       string `json:"original_name"`
	PreviewURL         string `json:"preview_url"`
	StoredURL          string `json:"stored_url"`
	ContentType        string `json:"content_type"`
	Width              *int   `json:"width"`
	Height             *int   `json:"height"`
	MediaAssetIsActive bool   `json:"media_asset_is_active"`
}
