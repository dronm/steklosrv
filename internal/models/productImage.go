package models

import "time"

const productImageRelation = "public.product_images"

type ProductImage struct {
	ID           string         `json:"id" primaryKey:"true"`
	ProductID    int            `json:"product_id" required:"true"`
	SortOrder    int            `json:"sort_order" required:"true"`
	OriginalName string         `json:"original_name"`
	StoredPath   string         `json:"stored_path"`
	StoredURL    string         `json:"stored_url"`
	PreviewPath  string         `json:"preview_path"`
	PreviewURL   string         `json:"preview_url"`
	ContentType  string         `json:"content_type"`
	SizeBytes    int64          `json:"size_bytes"`
	Width        *int           `json:"width"`
	Height       *int           `json:"height"`
	Metadata     map[string]any `json:"metadata"`
	CreatedAt    time.Time      `json:"created_at"`
	UpdatedAt    time.Time      `json:"updated_at"`
}

func (m ProductImage) Relation() string {
	return productImageRelation
}

type ProductImageKey struct {
	ID string `json:"id" primaryKey:"true" required:"true"`
}

func (m ProductImageKey) Relation() string {
	return productImageRelation
}

type ProductImageURLUploadInput struct {
	ProductID int    `json:"product_id" required:"true"`
	URL       string `json:"url" required:"true"`
	Name      string `json:"name"`
}

type ProductImageDeleteInput struct {
	ProductID int    `json:"product_id" required:"true"`
	ImageID   string `json:"image_id" required:"true"`
}

type ProductImageMoveInput struct {
	ProductID int    `json:"product_id" required:"true"`
	ImageID   string `json:"image_id" required:"true"`
	Direction string `json:"direction" required:"true"`
}

type ProductImageOrderItem struct {
	ID        string `json:"id" required:"true"`
	SortOrder int    `json:"sort_order" required:"true"`
}

type ProductImageSetOrderInput struct {
	ProductID int                     `json:"product_id" required:"true"`
	Images    []ProductImageOrderItem `json:"images" required:"true"`
}

type ProductImageRemoveWatermarkInput struct {
	ProductID int    `json:"product_id" required:"true"`
	ImageID   string `json:"image_id" required:"true"`
}
