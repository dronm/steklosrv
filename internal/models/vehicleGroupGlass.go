package models

import (
	"time"

	"github.com/dronm/modelbind"
	wmodels "github.com/dronm/webapp/models"
)

const vehicleGroupGlassProductListRelation = "public.vehicle_group_glass_products_list"

// VehicleGroupGlassProductList contains an unbound product whose first four
// Eurocode characters match the vehicle group Eurocode.
type VehicleGroupGlassProductList struct {
	VehicleGroupID               int                  `json:"vehicle_group_id" f:"vehicle_group_id"`
	ID                           int                  `json:"id" primaryKey:"true" srvCalc:"true"`
	ProductSource                ProductSource        `json:"product_source"`
	ProductSourceCode            string               `json:"product_source_code"`
	Source                       ProductListSourceRef `json:"source"`
	Eurocode                     *string              `json:"eurocode"`
	ArticleNum                   string               `json:"article_num"`
	ProductBrandID               int                  `json:"product_brand_id"`
	ProductBrand                 Ref                  `json:"product_brand"`
	ProductClassDescr            string               `json:"product_class_descr"`
	OriginalBrand                *string              `json:"original_brand"`
	SupplierID                   int                  `json:"supplier_id"`
	Supplier                     Ref                  `json:"supplier"`
	Description                  *string              `json:"description"`
	ProductKindID                int                  `json:"product_kind_id"`
	ProductKind                  Ref                  `json:"product_kind"`
	TechnicalDataSummary         string               `json:"technical_data_summary"`
	ProcessingComment            *string              `json:"processing_comment"`
	HasMissingRequiredParameters bool                 `json:"has_missing_required_parameters"`
	IsActive                     bool                 `json:"is_active"`
	UpdatedAt                    time.Time            `json:"updated_at"`
	SearchColumn                 string               `json:"-" f:"search_column"`
}

func (m VehicleGroupGlassProductList) Relation() string {
	return vehicleGroupGlassProductListRelation
}

func (m VehicleGroupGlassProductList) CollectionAgg() any {
	return &wmodels.TotCount{TotCount: 0}
}

type VehicleGroupGlassProductListInput struct {
	VehicleGroupID int
	Params         modelbind.CollectionParams
}

type VehicleGroupGlassContext struct {
	VehicleGroupID int                        `json:"vehicle_group_id"`
	VehicleBrandID int                        `json:"vehicle_brand_id"`
	Name           string                     `json:"name"`
	Eurocode       *string                    `json:"eurocode"`
	Variants       []VehicleGroupGlassVariant `json:"variants"`
}

type VehicleGroupGlassVariant struct {
	ID                    int                     `json:"id"`
	Name                  string                  `json:"name"`
	ArticleNum            string                  `json:"article_num"`
	IsBase                bool                    `json:"is_base"`
	YearFrom              int                     `json:"year_from"`
	YearTo                *int                    `json:"year_to"`
	Restyling             int                     `json:"restyling_num"`
	IsActive              bool                    `json:"is_active"`
	HasSummaryAnnotations bool                    `json:"has_summary_annotations"`
	HasSummaryRows        bool                    `json:"has_summary_rows"`
	Bodies                []VehicleGroupGlassBody `json:"bodies"`
}

type VehicleGroupGlassBody struct {
	ID       int    `json:"id"`
	Name     string `json:"name"`
	YearFrom int    `json:"year_from"`
	YearTo   *int   `json:"year_to"`
	IsActive bool   `json:"is_active"`
}

type VehicleGroupProductDistributeInput struct {
	ProductIDs             []int `json:"product_ids"`
	WholeGroupSelected     bool  `json:"whole_group_selected"`
	VehicleGroupVariantIDs []int `json:"vehicle_group_variant_ids"`
	VehicleGroupBodyIDs    []int `json:"vehicle_group_body_ids"`
}

type VehicleGroupProductDistributeRequest struct {
	VehicleGroupID int
	Input          VehicleGroupProductDistributeInput
}

type VehicleGroupProductDistributeResult struct {
	DistributionID         int   `json:"distribution_id"`
	VehicleGroupID         int   `json:"vehicle_group_id"`
	WholeGroupSelected     bool  `json:"whole_group_selected"`
	VehicleGroupVariantIDs []int `json:"vehicle_group_variant_ids"`
	VehicleGroupBodyIDs    []int `json:"vehicle_group_body_ids"`
	BoundProductIDs        []int `json:"bound_product_ids"`
	BoundProductCount      int   `json:"bound_product_count"`
}

type VehicleGroupGlassVariantSummaryRequest struct {
	VehicleGroupID        int
	VehicleGroupVariantID int
}

type VehicleGroupGlassSummaryAnnotation struct {
	ColumnCode  string `json:"column_code"`
	Label       string `json:"label"`
	Condition   string `json:"condition"`
	Differences string `json:"differences"`
	Features    string `json:"features"`
}

type VehicleGroupGlassSummaryRow struct {
	ProductClassCode        string            `json:"product_class_code"`
	ProductIDs              []int             `json:"product_ids"`
	BindingIDs              []int             `json:"binding_ids"`
	RepresentativeProductID int               `json:"representative_product_id"`
	Cells                   map[string]string `json:"cells"`
}

type VehicleGroupGlassVariantSummary struct {
	VehicleGroupID        int                                  `json:"vehicle_group_id"`
	VehicleGroupVariantID int                                  `json:"vehicle_group_variant_id"`
	Columns               []VehicleGroupGlassSummaryColumn     `json:"columns"`
	Rows                  []VehicleGroupGlassSummaryRow        `json:"rows"`
	Annotations           []VehicleGroupGlassSummaryAnnotation `json:"annotations"`
}

type VehicleGroupGlassSummaryAnnotationInput struct {
	ColumnCode  string `json:"column_code"`
	Condition   string `json:"condition"`
	Differences string `json:"differences"`
	Features    string `json:"features"`
}

type VehicleGroupGlassSummaryAnnotationsInput struct {
	Items []VehicleGroupGlassSummaryAnnotationInput `json:"items"`
}

type VehicleGroupGlassSummaryAnnotationsRequest struct {
	VehicleGroupID        int
	VehicleGroupVariantID int
	Input                 VehicleGroupGlassSummaryAnnotationsInput
}

type VehicleGroupGlassRemoveSummaryClassRequest struct {
	VehicleGroupID        int
	VehicleGroupVariantID int
	ProductClassCode      string
}

type VehicleGroupGlassRemoveSummaryClassResult struct {
	VehicleGroupID        int    `json:"vehicle_group_id"`
	VehicleGroupVariantID int    `json:"vehicle_group_variant_id"`
	ProductClassCode      string `json:"product_class_code"`
	AffectedBindingIDs    []int  `json:"affected_binding_ids"`
	AffectedProductIDs    []int  `json:"affected_product_ids"`
	UnboundProductIDs     []int  `json:"unbound_product_ids"`
}
