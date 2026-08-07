package services

import (
	"reflect"
	"testing"

	"github.com/dronm/steklomarket/internal/models"
	"github.com/dronm/steklomarket/internal/productsource"
)

func TestProductEurocodeSourceToProductSource(t *testing.T) {
	currentEurocode := " 8428AGABL-BGW "
	source := productEurocodeSource{
		ProductSource:     models.ProductSourceAgcCatalogue,
		ProductSourceCode: "AGC-1",
		Eurocode:          &currentEurocode,
		ArticleNum:        "AGC-1",
		ProductBrandCode:  "AGC",
		SupplierName:      "БСЗ",
		Description:       "Windshield with camera",
		SourceTechData:    "technical data",
		SourceFeatures:    "camera; rain sensor",
		ProductKindName:   "ветровое стекло",
		GlassColorCode:    "GN",
	}

	result := source.toProductSource()

	if result.RawEurocode != "8428AGABL-BGW" {
		t.Fatalf("RawEurocode = %q", result.RawEurocode)
	}
	if result.Eurocode != "8428AGABL" {
		t.Fatalf("Eurocode = %q", result.Eurocode)
	}
	if !reflect.DeepEqual(result.Options, []string{"camera", "rain sensor"}) {
		t.Fatalf("Options = %#v", result.Options)
	}
}

func TestWithEffectiveEurocodePreservesRawSourceEurocode(t *testing.T) {
	source := productsource.Product{
		Source:      models.ProductSourceAgcCatalogue,
		RawEurocode: "8428AGABL-BGW",
		Eurocode:    "8428AGABL",
	}

	result := withEffectiveEurocode(source, " 8428AGACM-BGW ")

	if result.RawEurocode != source.RawEurocode {
		t.Fatalf("RawEurocode = %q, want %q", result.RawEurocode, source.RawEurocode)
	}
	if result.Eurocode != "8428AGACM" {
		t.Fatalf("Eurocode = %q, want %q", result.Eurocode, "8428AGACM")
	}
}

func TestSplitProductSourceFeatures(t *testing.T) {
	result := splitProductSourceFeatures(" camera, rain sensor; ; VIN ")
	want := []string{"camera", "rain sensor", "VIN"}

	if !reflect.DeepEqual(result, want) {
		t.Fatalf("splitProductSourceFeatures() = %#v, want %#v", result, want)
	}
}
