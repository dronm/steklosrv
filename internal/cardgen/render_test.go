package cardgen

import (
	"strings"
	"testing"
)

// TestRenderWindscreenBaseDescription verifies the principal windscreen
// description renderers as one assembled block.
func TestRenderWindscreenBaseDescription(t *testing.T) {
	engine := NewEngine()
	baseBlock := SnapshotBlock{
		ID:          1,
		Code:        "base_description",
		OutputField: "description",
		SortOrder:   100,
		IsActive:    true,
		Lines: []SnapshotLine{
			activeRendererLine(1, "product_intro", "product_intro", 100),
			activeRendererLine(2, "glass_properties", "glass_properties", 200),
			activeRendererLine(3, "vehicle_applicability", "vehicle_applicability", 300),
		},
	}
	snapshot := TemplateSnapshot{
		Template: SnapshotTemplate{Code: "windscreen_avito_ru", ProductKindID: intPointer(1), IsActive: true},
		Blocks:   []SnapshotBlock{baseBlock},
	}
	input := Input{
		ProductKindID:         1,
		EurocodeGlassTypeCode: "A",
		Brand: Brand{
			Code:         "AGC",
			Name:         "AGC Automotive",
			CountryName:  "Япония",
			BrandGroupID: 1,
		},
		Features: map[string]bool{
			"rain_sensor":        true,
			"adas_camera":        true,
			"era_glonass_antenna": true,
		},
		Properties: map[string]bool{"acoustic": true},
		Parameters: map[string]Parameter{
			"camera_count": {Integer: intPointer(1)},
		},
		GlassColorCode:       "GA",
		GlassColorName:       "зелёное, детермальное, акустическое",
		SunStripColorName:    "голубая солнцезащитная полоса",
		VehicleApplicability: []string{"Toyota Camry (XV70) VIII (2017-2021 г.)"},
		SteeringPositionCode: "R",
	}

	output, err := engine.Render(snapshot, input)
	if err != nil {
		t.Fatalf("Render(): %v", err)
	}
	for _, expected := range []string{
		"Ветровое стекло оригинального производителя AGC Automotive (Япония)",
		"датчики (дождя и света)",
		"камера (ассистентов)",
		"и уникальными свойствами:",
		"для авто: Toyota Camry",
		"(руль справа).",
	} {
		if !strings.Contains(output.Description, expected) {
			t.Fatalf("expected %q in generated description:\n%s", expected, output.Description)
		}
	}
}

// TestSelectionGroupUsesMostSpecificMatchingLine verifies that priority selects
// the first matching line from a selection group.
func TestSelectionGroupUsesMostSpecificMatchingLine(t *testing.T) {
	engine := NewEngine()
	group := "comfort"
	snapshot := TemplateSnapshot{
		Template: SnapshotTemplate{Code: "test", IsActive: true},
		Blocks: []SnapshotBlock{{
			ID:          1,
			Code:        "base",
			OutputField: "description",
			IsActive:    true,
			Lines: []SnapshotLine{
				{
					ID:             1,
					Code:           "combined",
					SortOrder:      100,
					TextTemplate:   "combined",
					Condition:      allConditions(propertyCondition("acoustic"), propertyCondition("solar_control")),
					SelectionGroup: &group,
					Priority:       10,
					IsActive:       true,
				},
				{
					ID:             2,
					Code:           "acoustic",
					SortOrder:      100,
					TextTemplate:   "acoustic",
					Condition:      allConditions(propertyCondition("acoustic")),
					SelectionGroup: &group,
					Priority:       20,
					IsActive:       true,
				},
			},
		}},
	}

	output, err := engine.Render(snapshot, Input{Properties: map[string]bool{
		"acoustic":      true,
		"solar_control": true,
	}})
	if err != nil {
		t.Fatalf("Render(): %v", err)
	}
	if output.Description != "combined" {
		t.Fatalf("expected combined selection, got %q", output.Description)
	}
}

// TestBaseOptionsIncludesStandaloneLightSensor verifies standalone light-sensor
// wording in the product introduction.
func TestBaseOptionsIncludesStandaloneLightSensor(t *testing.T) {
	t.Parallel()

	options := baseOptions(Input{Features: map[string]bool{"light_sensor": true}})
	if len(options) != 1 || options[0] != "датчик света" {
		t.Fatalf("unexpected standalone light-sensor options: %#v", options)
	}
}

// activeRendererLine builds an active renderer-backed snapshot line for tests.
func activeRendererLine(id int, code string, renderer string, sortOrder int) SnapshotLine {
	return SnapshotLine{
		ID:           id,
		Code:         code,
		SortOrder:    sortOrder,
		RendererCode: &renderer,
		Condition:    map[string]any{},
		Params:       map[string]any{},
		Priority:     100,
		IsActive:     true,
	}
}

// allConditions builds an all-condition JSON value for tests.
func allConditions(items ...map[string]any) map[string]any {
	values := make([]any, 0, len(items))
	for _, item := range items {
		values = append(values, item)
	}
	return map[string]any{"all": values}
}

// propertyCondition builds a glass-property contains condition for tests.
func propertyCondition(value string) map[string]any {
	return map[string]any{
		"field": "product.glass_property",
		"op":    "contains",
		"value": value,
	}
}

// intPointer returns a pointer to an integer test value.
func intPointer(value int) *int {
	return &value
}
