// Package productsource defines normalized product data received from external suppliers.
package productsource

import (
	"errors"
	"fmt"
	"strings"

	"github.com/dronm/steklomarket/internal/models"
)

var (
	ErrInvalidSource      = errors.New("invalid product source")
	ErrSourceCodeRequired = errors.New("product source code is required")
	ErrArticleNumRequired = errors.New("product article number is required")
	ErrBrandRequired      = errors.New("product brand is required")
	ErrSupplierRequired   = errors.New("product supplier is required")
)

// Product contains supplier data normalized into a source-independent form.
// Values are not yet resolved into canonical product references.
type Product struct {
	Source        models.ProductSource `json:"source"`
	SourceCode    string               `json:"source_code"`
	ArticleNum    string               `json:"article_num"`
	Supplier      string               `json:"supplier"`
	RawEurocode   string               `json:"raw_eurocode"`
	Eurocode      string               `json:"eurocode"`
	Brand         string               `json:"brand"`
	Description   string               `json:"description"`
	TechnicalData string               `json:"technical_data"`
	Calibration   string               `json:"calibration"`
	Options       []string             `json:"options"`
	ProductType   string               `json:"product_type"`
	Color         string               `json:"color"`
	WidthMM       *float64             `json:"width_mm"`
	HeightMM      *float64             `json:"height_mm"`
	WeightKG      *float64             `json:"weight_kg"`
	SourceURL     string               `json:"source_url"`
}

// Validate checks fields required before source data can be resolved into a product.
func (p Product) Validate() error {
	if !p.Source.IsValid() {
		return fmt.Errorf("%w: %q", ErrInvalidSource, p.Source)
	}
	if strings.TrimSpace(p.SourceCode) == "" {
		return ErrSourceCodeRequired
	}
	if strings.TrimSpace(p.ArticleNum) == "" {
		return ErrArticleNumRequired
	}
	if strings.TrimSpace(p.Brand) == "" {
		return ErrBrandRequired
	}
	if strings.TrimSpace(p.Supplier) == "" {
		return ErrSupplierRequired
	}

	return nil
}

// OptionsText returns source options in a stable, human-readable form.
func (p Product) OptionsText() string {
	return strings.Join(p.Options, ", ")
}
