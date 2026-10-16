package models

import (
	"time"

	wmodels "github.com/dronm/webapp/models"
)

const productListRelation = "public.products_list"

// ProductListSourceRef identifies the source row from which the canonical
// product was created. The key deliberately contains the source discriminator
// so additional product sources can be routed without changing this contract.
type ProductListSourceRef struct {
	Keys struct {
		ProductSource     ProductSource `json:"product_source"`
		ProductSourceCode string        `json:"product_source_code"`
	} `json:"keys"`
	Descr string `json:"descr"`
}

// ProductListCodeRef is a descriptive reference to a catalogue keyed by code.
type ProductListCodeRef struct {
	Keys struct {
		Code string `json:"code"`
	} `json:"keys"`
	Descr string `json:"descr"`
}

// ProductList is the read-only projection returned by the product collection.
// Product detail/create/update continue to use Product.
type ProductList struct {
	ID                          int                  `json:"id" primaryKey:"true" srvCalc:"true"`
	ProductSource               ProductSource        `json:"product_source"`
	ProductSourceCode           string               `json:"product_source_code"`
	Source                      ProductListSourceRef `json:"source"`
	Eurocode                    *string              `json:"eurocode"`
	ArticleNum                  string               `json:"article_num"`
	ProductBrandID              int                  `json:"product_brand_id"`
	ProductBrand                Ref                  `json:"product_brand"`
	OriginalProductBrandID      *int                 `json:"original_product_brand_id"`
	OriginalProductBrand        *Ref                 `json:"original_product_brand"`
	OriginalBrand               *string              `json:"original_brand"`
	PrimaryOriginalNum          *string              `json:"primary_original_num"`
	ProductClassDescr           string               `json:"product_class_descr"`
	SupplierID                  int                  `json:"supplier_id"`
	Supplier                    Ref                  `json:"supplier"`
	Description                 *string              `json:"description"`
	ProductKindID               int                  `json:"product_kind_id"`
	ProductKind                 Ref                  `json:"product_kind"`
	GlassManufacturingTypeCode  *string              `json:"glass_manufacturing_type_code"`
	GlassManufacturingType      *ProductListCodeRef  `json:"glass_manufacturing_type"`
	GlassMountTypeCode          *string              `json:"glass_mount_type_code"`
	GlassMountType              *ProductListCodeRef  `json:"glass_mount_type"`
	VehicleSteeringPositionCode *string              `json:"vehicle_steering_position_code"`
	VehicleSteeringPosition     *ProductListCodeRef  `json:"vehicle_steering_position"`
	GlassColorID                *int                 `json:"glass_color_id"`
	GlassColor                  *Ref                 `json:"glass_color"`
	SunStripColorID             *int                 `json:"sun_strip_color_id"`
	SunStripColor               *Ref                 `json:"sun_strip_color"`
	GlassChangeCode             *string              `json:"glass_change_code"`
	GlassChange                 *ProductListCodeRef  `json:"glass_change"`
	ProcessingComment           *string              `json:"processing_comment"`
	IsActive                    bool                 `json:"is_active"`
	CreatedAt                   time.Time            `json:"created_at"`
	UpdatedAt                   time.Time            `json:"updated_at"`
	SearchColumn                string               `json:"-" f:"search_column"`
}

func (m ProductList) Relation() string {
	return productListRelation
}

func (m ProductList) CollectionAgg() any {
	return &wmodels.TotCount{TotCount: 0}
}
