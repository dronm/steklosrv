package services

import (
	"encoding/json"
	"reflect"
	"slices"
	"testing"

	"github.com/dronm/steklomarket/internal/models"
)

func TestPhotoOptionFirstProductEmptyContext(t *testing.T) {
	for _, products := range [][]photoOptionProduct{nil, {}} {
		optionContext := buildPhotoOptionContext(4, products, photoOptionTestDefinitions())
		if optionContext.FirstProductID != nil || optionContext.ProductCount != 0 {
			t.Fatalf("no distributed products must have no first product: %+v", optionContext)
		}
		data, err := json.Marshal(optionContext)
		if err != nil {
			t.Fatalf("encode photo option context: %v", err)
		}
		var response map[string]json.RawMessage
		if err := json.Unmarshal(data, &response); err != nil {
			t.Fatalf("decode photo option context response: %v", err)
		}
		if value, exists := response["first_product_id"]; !exists || string(value) != "null" {
			t.Fatalf("empty context must expose first_product_id as JSON null, got %s (present %v)", value, exists)
		}
	}
}

func TestPhotoOptionFirstProductDoesNotDependOnHavingOptions(t *testing.T) {
	optionContext := buildPhotoOptionContext(4, []photoOptionProduct{
		{ID: 9, Features: map[string]bool{"camera_heat": true}},
		{ID: 3, Features: map[string]bool{"rain_sensor": false}},
	}, photoOptionTestDefinitions())
	if optionContext.FirstProductID == nil || *optionContext.FirstProductID != 3 || optionContext.ProductCount != 2 {
		t.Fatalf("the first product must include a product with no enabled options: %+v", optionContext)
	}
	if len(optionContext.Options) != 1 {
		t.Fatalf("adding first-product identity must preserve aggregate option scope: %+v", optionContext.Options)
	}
	option := findPhotoOption(t, optionContext, "camera_heat")
	if !reflect.DeepEqual(option.ProductIDs, []int{9}) || option.AllProducts || option.ProductCount != 1 {
		t.Fatalf("the second product's feature must retain its own scope: %+v", option)
	}
	if got := firstProductPhotoOptionCodes(optionContext); len(got) != 0 {
		t.Fatalf("a first product without options must show no options, got %v", got)
	}
	if !reflect.DeepEqual(optionContext.EquipmentLabels, []string{"ОБОГРЕВ КАМЕРЫ"}) {
		t.Fatalf("first-product identity must preserve aggregate equipment labels: %v", optionContext.EquipmentLabels)
	}
}

func TestPhotoOptionFirstProductChoosesLowestDistinctID(t *testing.T) {
	products := photoOptionTestProducts()
	first, second := products[0], products[1]
	first.ID, second.ID = 7, 28
	lowest := first
	lowest.ID = 2
	optionContext := buildPhotoOptionContext(4, []photoOptionProduct{
		second, first, second, lowest, first, lowest,
	}, photoOptionTestDefinitions())
	if optionContext.FirstProductID == nil || *optionContext.FirstProductID != 2 || optionContext.ProductCount != 3 {
		t.Fatalf("unordered duplicate rows must select the lowest distinct product ID once: %+v", optionContext)
	}
	common := findPhotoOption(t, optionContext, "rain_sensor")
	if !common.AllProducts || common.ProductCount != 3 || !reflect.DeepEqual(common.ProductIDs, []int{2, 7, 28}) {
		t.Fatalf("first-product selection must preserve distinct option membership: %+v", common)
	}
	data, err := json.Marshal(optionContext)
	if err != nil {
		t.Fatalf("encode populated photo option context: %v", err)
	}
	var response map[string]json.RawMessage
	if err := json.Unmarshal(data, &response); err != nil {
		t.Fatalf("decode populated photo option context response: %v", err)
	}
	if string(response["first_product_id"]) != "2" {
		t.Fatalf("first product must be exposed as its numeric ID, got %s", response["first_product_id"])
	}
}

func TestPhotoOptionFirstProductUsesExistingProductScope(t *testing.T) {
	optionContext := buildPhotoOptionContext(4, []photoOptionProduct{
		{ID: 8, Features: map[string]bool{"rain_sensor": true, "full_heat_wire": true}},
		{ID: 7, Features: map[string]bool{"rain_sensor": true, "camera_heat": true}},
	}, photoOptionTestDefinitions())
	if optionContext.FirstProductID == nil || *optionContext.FirstProductID != 7 {
		t.Fatalf("first product selection = %+v, want 7", optionContext.FirstProductID)
	}
	if got := firstProductPhotoOptionCodes(optionContext); !reflect.DeepEqual(got, []string{"rain_sensor", "camera_heat"}) {
		t.Fatalf("first-product filter must include shared and first-only features, got %v", got)
	}
	secondOnly := findPhotoOption(t, optionContext, "full_heat_wire")
	if !reflect.DeepEqual(secondOnly.ProductIDs, []int{8}) || secondOnly.AllProducts || slices.Contains(secondOnly.ProductIDs, *optionContext.FirstProductID) {
		t.Fatalf("second-only feature must remain in aggregate context while excluded from first product: %+v", secondOnly)
	}
}

func TestPhotoOptionFirstProductPreservesSemanticSignature(t *testing.T) {
	products := photoOptionTestProducts()
	baseline := buildPhotoOptionContext(4, products, photoOptionTestDefinitions())
	products[0].ID, products[1].ID = 70, 80
	redistributed := buildPhotoOptionContext(4, []photoOptionProduct{products[1], products[0]}, photoOptionTestDefinitions())
	if baseline.FirstProductID == nil || redistributed.FirstProductID == nil || *baseline.FirstProductID != 7 || *redistributed.FirstProductID != 70 {
		t.Fatalf("redistribution must update first-product identity: before = %+v, after = %+v", baseline.FirstProductID, redistributed.FirstProductID)
	}
	if baseline.Signature != redistributed.Signature {
		t.Fatalf("equivalent aggregate options must preserve the existing photo signature despite changed first-product identity: %s vs %s", baseline.Signature, redistributed.Signature)
	}
	if !reflect.DeepEqual(baseline.EquipmentLabels, redistributed.EquipmentLabels) || baseline.ProductCount != redistributed.ProductCount || len(baseline.BrandProfiles) != len(redistributed.BrandProfiles) {
		t.Fatal("first-product identity must preserve aggregate count, equipment labels, and brand profiles")
	}
	withoutFirst := *baseline
	withoutFirst.FirstProductID = nil
	if photoOptionContextSignature(&withoutFirst) != baseline.Signature {
		t.Fatal("first_product_id must remain outside the existing photo dependency signature")
	}
}

func firstProductPhotoOptionCodes(optionContext *models.VehicleGroupPhotoOptionContext) []string {
	result := make([]string, 0)
	if optionContext.FirstProductID == nil {
		return result
	}
	for _, option := range optionContext.Options {
		if slices.Contains(option.ProductIDs, *optionContext.FirstProductID) {
			result = append(result, option.Code)
		}
	}
	return result
}
