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
		"options",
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
