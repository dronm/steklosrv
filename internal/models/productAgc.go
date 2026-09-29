package models

import (
	"time"

	"github.com/dronm/modelbind"
	wmodels "github.com/dronm/webapp/models"
)

const productsAgcRelation = "products_agc"

type ProductAgcItemImage struct {
	Src      string `json:"src"`       // the original source
	FileName string `json:"file_name"` // calculated file name
	Alt      string `json:"alt"`
}

type ProductAgcItemCertificate struct {
	Number   string `json:"number"`
	Src      string `json:"src"`
	FileName string `json:"file_name"`
}

type ProductAgcItemVehicle struct {
	Brand        string `json:"brand"`
	Model        string `json:"model"`
	YearBodyType string `json:"year_body_type"`
}

type ProductAgcAttrs struct {
	EuroCode     string                     `json:"euro_code"`
	AGCCode      string                     `json:"agc_code"`
	OESCode      string                     `json:"oes_code"`
	Name         string                     `json:"name"`
	Href         string                     `json:"href"`
	Status       string                     `json:"status"`
	PricePartner float64                    `json:"price_partner"`
	PriceBase    float64                    `json:"price_base"`
	Images       []ProductAgcItemImage      `json:"image"`
	Certificate  *ProductAgcItemCertificate `json:"certificate,omitempty"`
	Height       *float64                   `json:"height"`
	Length       *float64                   `json:"length"`
	Weight       *float64                   `json:"weight"`
	Producer     string                     `json:"producer"`
	Options      []string                   `json:"options"`
	Color        string                     `json:"color"`
	ProductType  string                     `json:"product_type"`
	TechData     *string                    `json:"tech_data"`
	Calibration  *string                    `json:"calibration"`
	Stock        map[string]int             `json:"stock"` // 0, 1, 2- for many
	Vehicles     []ProductAgcItemVehicle    `json:"vehicles"`
}

type ProductAgc struct {
	AgcCode      string          `json:"agc_code" primaryKey:"true"`
	Attrs        ProductAgcAttrs `json:"attrs"`
	UpdatedAt    time.Time       `json:"updated_at"`
	IsNew        bool            `json:"is_new"`
	Processed    bool            `json:"processed"`
	Active       bool            `json:"active"`
	SearchColumn string          `f:"search_column"` // is not included in select
}

func (m ProductAgc) Relation() string {
	return productsAgcRelation
}

func (m ProductAgc) CollectionAgg() any {
	return &wmodels.TotCount{TotCount: 0}
}

type ProductAgcKey struct {
	AgcCode string `json:"agc_code" primaryKey:"true" required:"true"`
}

func (m ProductAgcKey) Relation() string {
	return productsAgcRelation
}

type UpdateProductAgcRequest struct {
	AgcCode string
	Input   modelbind.ModelInput[*ProductAgc]
}

type ProductAgcProcessInput struct {
	AgcCode string `json:"agc_code"`
}
