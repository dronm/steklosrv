//go:build integration

package apitest

import (
	"net/http"
	"net/url"
	"testing"
)

func TestCardConfigurationInitialValues(t *testing.T) {
	c := NewClient(t)
	c.Login(t)

	templates := seededCardConfigurationRows(t, c, "/api/card-templates", nil)
	templateByCode := seededCardConfigurationRowsByCode(templates)

	templateCases := []struct {
		code            string
		marketplaceCode string
		isActive        bool
	}{
		{code: "windscreen_avito_ru", marketplaceCode: "avito", isActive: true},
		{code: "windscreen_drom_ru", marketplaceCode: "drom", isActive: true},
		{code: "windscreen_ozon_ru", marketplaceCode: "ozon", isActive: false},
	}
	for _, tc := range templateCases {
		row, ok := templateByCode[tc.code]
		if !ok {
			t.Fatalf("initial card template %q was not returned", tc.code)
		}
		if got := StringFromJSON(t, row, "marketplace_code"); got != tc.marketplaceCode {
			t.Fatalf("card template %q: expected marketplace %q, got %q", tc.code, tc.marketplaceCode, got)
		}
		if got, ok := row["is_active"].(bool); !ok || got != tc.isActive {
			t.Fatalf("card template %q: expected is_active=%t, got %#v", tc.code, tc.isActive, row["is_active"])
		}
	}

	blocks := seededCardConfigurationRows(t, c, "/api/card-blocks", nil)
	blockByCode := seededCardConfigurationRowsByCode(blocks)
	activeBlockCodes := []string{
		"base_description",
		"technical_characteristics",
		"catalogue_numbers",
		"applicability",
		"options",
	}
	for _, code := range activeBlockCodes {
		row, ok := blockByCode[code]
		if !ok {
			t.Fatalf("initial active card block %q was not returned", code)
		}
		if row["is_active"] != true {
			t.Fatalf("initial card block %q must be active, got %#v", code, row["is_active"])
		}
	}

	incompleteBlockCodes := []string{
		"marketplace_title_avito",
		"marketplace_title_drom",
		"marketplace_title_ozon",
		"package_contents",
		"payment",
		"delivery",
		"warranty_quality",
		"arg",
		"original_glass",
		"advertisement",
		"work_schedule",
	}
	for _, code := range incompleteBlockCodes {
		row, ok := blockByCode[code]
		if !ok {
			t.Fatalf("initial placeholder card block %q was not returned", code)
		}
		if row["is_active"] != false {
			t.Fatalf("unfinished card block %q must be inactive, got %#v", code, row["is_active"])
		}
	}

	baseBlockID := IntFromJSON(t, blockByCode["base_description"], "id")
	baseLines := seededCardConfigurationRows(t, c, "/api/card-block-lines", map[string]any{
		"card_block_id": map[string]any{"o": "e", "v": baseBlockID},
	})
	baseLineByCode := seededCardConfigurationRowsByCode(baseLines)
	for _, code := range []string{
		"product_intro",
		"glass_properties",
		"vehicle_applicability",
		"characteristics_match_photos",
		"acoustic_price_warning",
		"athermal_agc_explanation",
		"acoustic_athermal_mgc_benefit",
	} {
		if _, ok := baseLineByCode[code]; !ok {
			t.Fatalf("initial base-description line %q was not returned", code)
		}
	}
	requireCardLineParamString(
		t,
		baseLineByCode["characteristics_match_photos"],
		"separator_before",
		"\n",
	)
	requireCardLineParamString(
		t,
		baseLineByCode["athermal_agc_explanation"],
		"separator_before",
		"\n",
	)
	separatorCondition, ok := cardLineParams(
		t,
		baseLineByCode["athermal_agc_explanation"],
	)["separator_before_condition"].(map[string]any)
	if !ok || separatorCondition["value"] != "acoustic" {
		t.Fatalf("AGC dethermal explanation has invalid separator condition: %#v", separatorCondition)
	}

	technicalBlockID := IntFromJSON(t, blockByCode["technical_characteristics"], "id")
	technicalLines := seededCardConfigurationRows(t, c, "/api/card-block-lines", map[string]any{
		"card_block_id": map[string]any{"o": "e", "v": technicalBlockID},
	})
	if len(technicalLines) != 23 {
		t.Fatalf("expected 23 populated technical-characteristic lines, got %d", len(technicalLines))
	}
	technicalLineByCode := seededCardConfigurationRowsByCode(technicalLines)
	for _, code := range []string{
		"technical_heading",
		"glass_type",
		"installation_side",
		"technical_data",
		"dimensions_weight",
		"manufacturer",
		"camera_window",
		"heating",
		"certification_marking",
		"certification_compliance",
	} {
		if _, ok := technicalLineByCode[code]; !ok {
			t.Fatalf("initial technical-characteristic line %q was not returned", code)
		}
	}

	catalogueBlockID := IntFromJSON(t, blockByCode["catalogue_numbers"], "id")
	catalogueLines := seededCardConfigurationRows(t, c, "/api/card-block-lines", map[string]any{
		"card_block_id": map[string]any{"o": "e", "v": catalogueBlockID},
	})
	if len(catalogueLines) != 5 {
		t.Fatalf("expected 5 populated catalogue-number lines, got %d", len(catalogueLines))
	}
	catalogueLineByCode := seededCardConfigurationRowsByCode(catalogueLines)
	for _, code := range []string{
		"catalogue_heading",
		"primary_oem_number",
		"oem_cross_numbers",
		"oem_number_variants",
		"manufacturer_articles",
	} {
		if _, ok := catalogueLineByCode[code]; !ok {
			t.Fatalf("initial catalogue-number line %q was not returned", code)
		}
	}

	applicabilityBlockID := IntFromJSON(t, blockByCode["applicability"], "id")
	applicabilityLines := seededCardConfigurationRows(t, c, "/api/card-block-lines", map[string]any{
		"card_block_id": map[string]any{"o": "e", "v": applicabilityBlockID},
	})
	if len(applicabilityLines) != 7 {
		t.Fatalf("expected 7 populated applicability lines, got %d", len(applicabilityLines))
	}
	applicabilityLineByCode := seededCardConfigurationRowsByCode(applicabilityLines)
	for _, code := range []string{
		"applicability_heading",
		"applicability_intro",
		"applicability_vehicles",
		"applicability_note_heading",
		"applicability_steering",
		"applicability_annotations",
		"applicability_calibration",
	} {
		if _, ok := applicabilityLineByCode[code]; !ok {
			t.Fatalf("initial applicability line %q was not returned", code)
		}
	}
	if _, ok := applicabilityLineByCode["applicability_oem_narrative"]; ok {
		t.Fatal("red/deferred applicability line N+2 must not be seeded")
	}

	optionsBlockID := IntFromJSON(t, blockByCode["options"], "id")
	optionLines := seededCardConfigurationRows(t, c, "/api/card-block-lines", map[string]any{
		"card_block_id": map[string]any{"o": "e", "v": optionsBlockID},
	})
	if len(optionLines) != 19 {
		t.Fatalf("expected 19 populated option lines, got %d", len(optionLines))
	}
	optionLineByCode := seededCardConfigurationRowsByCode(optionLines)
	for _, code := range []string{
		"options_heading",
		"option_light_sensor",
		"option_rain_sensor",
		"option_humidity_sensor",
		"option_era_glonass",
		"option_adas_camera",
		"option_camera_heat",
		"option_wiper_heat",
		"option_full_heat_wire",
		"option_full_heat_film",
		"option_antenna",
		"option_solar_control",
		"option_athermal",
		"option_acoustic",
		"option_hud",
		"option_sun_strip",
		"option_left_hand_drive",
		"option_right_hand_drive",
		"option_vin_window",
	} {
		if _, ok := optionLineByCode[code]; !ok {
			t.Fatalf("initial option line %q was not returned", code)
		}
	}

	for _, tc := range templateCases {
		templateID := IntFromJSON(t, templateByCode[tc.code], "id")
		mappings := seededCardConfigurationRows(t, c, "/api/card-template-blocks", map[string]any{
			"card_template_id": map[string]any{"o": "e", "v": templateID},
		})
		if len(mappings) != 14 {
			t.Fatalf("card template %q: expected 14 initial block mappings, got %d", tc.code, len(mappings))
		}

		baseFound := false
		for _, mapping := range mappings {
			if IntFromJSON(t, mapping, "card_block_id") != baseBlockID {
				continue
			}
			baseFound = true
			if got := StringFromJSON(t, mapping, "output_field"); got != "description" {
				t.Fatalf("card template %q: base block output field is %q", tc.code, got)
			}
		}
		if !baseFound {
			t.Fatalf("card template %q: base-description mapping was not returned", tc.code)
		}
	}

	parameterValues := fetchCollectionRows(t, c, "/api/glass-feature-parameter-values", 500)
	expectedLookupValues := map[string]string{
		"sensor_shape.unknown":      "???",
		"option_mount_type.none":    "-",
		"option_mount_type.unknown": "???",
		"moulding_type.unknown":     "???",
		"camera_shape.unknown":      "???",
	}
	for _, rawRow := range parameterValues {
		row, ok := rawRow.(map[string]any)
		if !ok {
			continue
		}
		parameterCode, _ := row["parameter_code"].(string)
		code, _ := row["code"].(string)
		key := parameterCode + "." + code
		if shortName, expected := expectedLookupValues[key]; expected && row["name_short"] == shortName {
			delete(expectedLookupValues, key)
		}
	}
	if len(expectedLookupValues) != 0 {
		t.Fatalf("workbook lookup values were not seeded: %#v", expectedLookupValues)
	}

	producerLabels := map[string]string{
		"Pilkington": "Pilkington (Англия)",
		"Asahimas":   "Asahimas (Япония)",
		"FYG":        "Fuyao (Китай)",
	}
	for code, want := range producerLabels {
		row := c.DoJSON(
			t,
			http.MethodGet,
			"/api/catalogue-items/producer/"+url.PathEscape(code),
			nil,
			http.StatusOK,
		)
		if got := StringFromJSON(t, row, "marketplace_label"); got != want {
			t.Fatalf("producer %q marketplace_label = %q, want %q", code, got, want)
		}
	}
}

func cardLineParams(t *testing.T, row map[string]any) map[string]any {
	t.Helper()

	params, ok := row["params"].(map[string]any)
	if !ok {
		t.Fatalf("card line has invalid params: %#v", row["params"])
	}
	return params
}

func requireCardLineParamString(
	t *testing.T,
	row map[string]any,
	key string,
	want string,
) {
	t.Helper()

	if got := cardLineParams(t, row)[key]; got != want {
		t.Fatalf("card line param %q = %#v, want %q", key, got, want)
	}
}

func seededCardConfigurationRows(
	t *testing.T,
	c *Client,
	path string,
	filter map[string]any,
) []map[string]any {
	t.Helper()

	params := map[string]any{
		"from":  0,
		"count": 50,
	}
	if filter != nil {
		params["filter"] = []any{map[string]any{"f": filter}}
	}
	response := c.DoJSON(
		t,
		http.MethodGet,
		path+"?params="+url.QueryEscape(mustCollectionParamsJSON(t, params)),
		nil,
		http.StatusOK,
	)
	rawRows, ok := response["rows"].([]any)
	if !ok {
		t.Fatalf("GET %s: expected rows array, got %T", path, response["rows"])
	}

	rows := make([]map[string]any, 0, len(rawRows))
	for _, rawRow := range rawRows {
		row, ok := rawRow.(map[string]any)
		if !ok {
			t.Fatalf("GET %s: expected row object, got %T", path, rawRow)
		}
		rows = append(rows, row)
	}
	return rows
}

func seededCardConfigurationRowsByCode(rows []map[string]any) map[string]map[string]any {
	result := make(map[string]map[string]any, len(rows))
	for _, row := range rows {
		code, _ := row["code"].(string)
		if code != "" {
			result[code] = row
		}
	}
	return result
}
