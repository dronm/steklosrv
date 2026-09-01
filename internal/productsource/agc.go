package productsource

import (
	"strings"

	"github.com/dronm/steklomarket/internal/models"
)

const (
	AGCSupplierName      = "БСЗ"
	agcEurocodeSuffixBGW = "-BGW"
)

// FromAGC converts AGC catalogue attributes into normalized source product data.
func FromAGC(attrs models.ProductAgcAttrs) Product {
	rawEurocode := strings.TrimSpace(attrs.EuroCode)
	sourceCode := strings.TrimSpace(attrs.AGCCode)

	return Product{
		Source:        models.ProductSourceAgcCatalogue,
		SourceCode:    sourceCode,
		ArticleNum:    sourceCode,
		Supplier:      AGCSupplierName,
		RawEurocode:   rawEurocode,
		Eurocode:      NormalizeAGCEurocode(rawEurocode),
		Brand:         strings.TrimSpace(attrs.Producer),
		Description:   strings.TrimSpace(attrs.Name),
		TechnicalData: strings.TrimSpace(pointerStringValue(attrs.TechData)),
		Calibration:   strings.TrimSpace(pointerStringValue(attrs.Calibration)),
		Options:       normalizeStringList(attrs.Options),
		ProductType:   strings.TrimSpace(attrs.ProductType),
		Color:         strings.TrimSpace(attrs.Color),
		WidthMM:       cloneFloat64Pointer(attrs.Length),
		HeightMM:      cloneFloat64Pointer(attrs.Height),
		WeightKG:      cloneFloat64Pointer(attrs.Weight),
		SourceURL:     strings.TrimSpace(attrs.Href),
	}
}

// NormalizeAGCEurocode removes source-specific decorations from an AGC Eurocode.
// Generic Eurocode normalization remains the responsibility of package eurocode.
func NormalizeAGCEurocode(raw string) string {
	value := strings.TrimSpace(raw)
	if len(value) < len(agcEurocodeSuffixBGW) {
		return value
	}

	suffixStart := len(value) - len(agcEurocodeSuffixBGW)
	if strings.EqualFold(value[suffixStart:], agcEurocodeSuffixBGW) {
		return strings.TrimSpace(value[:suffixStart])
	}

	return value
}

func pointerStringValue(value *string) string {
	if value == nil {
		return ""
	}

	return *value
}

func normalizeStringList(values []string) []string {
	if len(values) == 0 {
		return nil
	}

	result := make([]string, 0, len(values))
	for _, value := range values {
		value = strings.TrimSpace(value)
		if value == "" {
			continue
		}

		result = append(result, value)
	}

	if len(result) == 0 {
		return nil
	}

	return result
}

func cloneFloat64Pointer(value *float64) *float64 {
	if value == nil {
		return nil
	}

	cloned := *value
	return &cloned
}
