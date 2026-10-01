package models

import (
	"time"

	wmodels "github.com/dronm/webapp/models"
)

const (
	productBrandGlassPhotoRelation     = "public.product_brand_glass_photos"
	productBrandGlassPhotoListRelation = "public.product_brand_glass_photos_list"
)

// ProductBrandGlassPhoto contains the editable options for a manufacturer's photo.
// Server fields are returned on insertion and rejected by the update service.
type ProductBrandGlassPhoto struct {
	ID              int        `json:"id" primaryKey:"true" srvCalc:"true"`
	ProductBrandID  int        `json:"product_brand_id" required:"true"`
	PhotoColor      PhotoColor `json:"photo_color" required:"true" enum:"photo_color"`
	IsAcoustic      bool       `json:"is_acoustic"`
	HasHUD          bool       `json:"has_hud"`
	HasFullHeatWire bool       `json:"has_full_heat_wire"`
	BSZManufactured bool       `json:"bsz_manufactured"`
	MediaAssetID    *string    `json:"media_asset_id"`
	IsActive        bool       `json:"is_active"`
	CreatedAt       time.Time  `json:"created_at" srvCalc:"true"`
	UpdatedAt       time.Time  `json:"updated_at" srvCalc:"true"`
}

func (m ProductBrandGlassPhoto) Relation() string {
	return productBrandGlassPhotoRelation
}

type ProductBrandGlassPhotoKey struct {
	ID int `json:"id" primaryKey:"true" required:"true"`
}

func (m ProductBrandGlassPhotoKey) Relation() string {
	return productBrandGlassPhotoRelation
}

type ProductBrandGlassPhotoListKey struct {
	ID int `json:"id" primaryKey:"true" required:"true"`
}

func (m ProductBrandGlassPhotoListKey) Relation() string {
	return productBrandGlassPhotoListRelation
}

type ProductBrandGlassPhotoList struct {
	ID                 int        `json:"id" primaryKey:"true"`
	ProductBrandID     int        `json:"product_brand_id"`
	ProductBrandName   string     `json:"product_brand_name"`
	ProductBrandCode   string     `json:"product_brand_code"`
	ProductBrandsRef   Ref        `json:"product_brands_ref"`
	PhotoColor         PhotoColor `json:"photo_color"`
	IsAcoustic         bool       `json:"is_acoustic"`
	HasHUD             bool       `json:"has_hud"`
	HasFullHeatWire    bool       `json:"has_full_heat_wire"`
	BSZManufactured    bool       `json:"bsz_manufactured"`
	MediaAssetID       *string    `json:"media_asset_id"`
	IsActive           bool       `json:"is_active"`
	CreatedAt          time.Time  `json:"created_at"`
	UpdatedAt          time.Time  `json:"updated_at"`
	MediaAssetName     string     `json:"media_asset_name"`
	OriginalName       string     `json:"original_name"`
	PreviewPath        *string    `json:"preview_path"`
	StoredPath         string     `json:"stored_path"`
	ContentType        string     `json:"content_type"`
	Width              *int       `json:"width"`
	Height             *int       `json:"height"`
	MediaAssetIsActive bool       `json:"media_asset_is_active"`
	SearchColumn       string     `json:"-" f:"search_column"`
}

func (m ProductBrandGlassPhotoList) Relation() string {
	return productBrandGlassPhotoListRelation
}

func (m ProductBrandGlassPhotoList) CollectionAgg() any {
	return &wmodels.TotCount{TotCount: 0}
}

// ProductBrandGlassPhotoResponse exposes public URLs, without storage paths.
type ProductBrandGlassPhotoResponse struct {
	ID                 int        `json:"id"`
	ProductBrandID     int        `json:"product_brand_id"`
	ProductBrandName   string     `json:"product_brand_name"`
	ProductBrandCode   string     `json:"product_brand_code"`
	ProductBrandsRef   Ref        `json:"product_brands_ref"`
	PhotoColor         PhotoColor `json:"photo_color"`
	IsAcoustic         bool       `json:"is_acoustic"`
	HasHUD             bool       `json:"has_hud"`
	HasFullHeatWire    bool       `json:"has_full_heat_wire"`
	BSZManufactured    bool       `json:"bsz_manufactured"`
	MediaAssetID       *string    `json:"media_asset_id"`
	IsActive           bool       `json:"is_active"`
	CreatedAt          time.Time  `json:"created_at"`
	UpdatedAt          time.Time  `json:"updated_at"`
	MediaAssetName     string     `json:"media_asset_name"`
	OriginalName       string     `json:"original_name"`
	PreviewURL         string     `json:"preview_url"`
	StoredURL          string     `json:"stored_url"`
	ContentType        string     `json:"content_type"`
	Width              *int       `json:"width"`
	Height             *int       `json:"height"`
	MediaAssetIsActive bool       `json:"media_asset_is_active"`
}
