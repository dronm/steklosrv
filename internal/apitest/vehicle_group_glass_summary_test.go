//go:build integration

package apitest

import (
	"fmt"
	"net/http"
	"net/url"
	"testing"
)

func TestVehicleGroupGlassSubgroupSummaryAndClassRemoval(t *testing.T) {
	c := NewClient(t)
	c.Login(t)

	eurocodePrefix := vehicleGroupGlassTestEurocodePrefix(t)
	group := createVehicleGroupWithBase(t, c, "glass_subgroup_summary_group")
	c.DoJSON(t, http.MethodPatch, fmt.Sprintf("/api/vehicle-groups/%d", group.ID), map[string]any{
		"eurocode": eurocodePrefix,
	}, http.StatusOK)

	regionCode := createVehicleRegionCatalogueItem(t, c, "glass_subgroup_summary_region")
	variant := c.DoJSON(t, http.MethodPost, "/api/vehicle-group-variants", map[string]any{
		"vehicle_group_id": group.ID,
		"article_num":      TestID("glass_subgroup_summary_variant_article"),
		"is_base":          false,
		"year_from":        2022,
		"year_to":          2026,
		"region_code":      regionCode,
		"restyling_num":    1,
		"name_cache":       "Summary restyling",
		"is_active":        true,
	}, http.StatusCreated)
	variantID := IntFromJSON(t, variant, "id")

	kindID := createProductKind(t, c, "GLASS_SUBGROUP_SUMMARY_KIND")
	productID := createProductWithEurocodeAndKind(
		t,
		c,
		"GLASS_SUBGROUP_SUMMARY_PRODUCT",
		eurocodePrefix+"SUMMARY",
		kindID,
	)
	c.DoJSON(t, http.MethodPatch, fmt.Sprintf("/api/products/%d", productID), map[string]any{
		"product_class": []map[string]any{
			{
				"is_selected": true,
				"code":        "OEM",
			},
		},
		"glass_property": []string{"acoustic", "solar_control"},
		"features": []map[string]any{
			{
				"glass_feature_code":    "wiper_heat",
				"value":                 true,
				"eurocode_option_codes": []string{"H"},
			},
		},
	}, http.StatusOK)

	t.Cleanup(func() {
		deleteVehicleGroupProductBindings(t, c, group.ID)
	})

	c.DoJSON(
		t,
		http.MethodPost,
		fmt.Sprintf("/api/vehicle-groups/%d/glasses/distribute", group.ID),
		map[string]any{
			"product_ids":               []int{productID},
			"whole_group_selected":      false,
			"vehicle_group_variant_ids": []int{group.BaseVariantID, variantID},
			"vehicle_group_body_ids":    []int{},
		},
		http.StatusCreated,
	)

	baseSummaryPath := fmt.Sprintf(
		"/api/vehicle-groups/%d/glasses/variants/%d/summary",
		group.ID,
		group.BaseVariantID,
	)
	variantSummaryPath := fmt.Sprintf(
		"/api/vehicle-groups/%d/glasses/variants/%d/summary",
		group.ID,
		variantID,
	)

	baseSummary := c.DoJSON(t, http.MethodGet, baseSummaryPath, nil, http.StatusOK)
	baseRow := requireGlassSummaryClassRow(t, baseSummary, "OEM")
	if got := summaryCell(t, baseRow, "eurocode"); got != eurocodePrefix+"SUMMARY" {
		t.Fatalf("unexpected summary Eurocode %q", got)
	}
	if got := summaryCell(t, baseRow, "acoustic"); got != "+" {
		t.Fatalf("unexpected acoustic summary %q", got)
	}
	if got := summaryCell(t, baseRow, "protection"); got != "детерм." {
		t.Fatalf("unexpected protection summary %q", got)
	}
	if got := summaryCell(t, baseRow, "wiper_heat"); got != "+" {
		t.Fatalf("unexpected wiper-heating summary %q", got)
	}

	c.DoJSON(
		t,
		http.MethodPatch,
		baseSummaryPath+"-conditions",
		map[string]any{
			"items": []map[string]any{
				{
					"column_code": "product_class",
					"condition":   "Недопустимое условие",
				},
			},
		},
		http.StatusBadRequest,
	)

	conditionResponse := c.DoJSON(
		t,
		http.MethodPatch,
		baseSummaryPath+"-conditions",
		map[string]any{
			"items": []map[string]any{
				{
					"column_code": "wiper_heat",
					"condition":   "Тестовое условие",
				},
			},
		},
		http.StatusOK,
	)
	assertGlassSummaryCondition(t, conditionResponse, "wiper_heat", "Тестовое условие")

	firstRemoval := c.DoJSON(
		t,
		http.MethodDelete,
		baseSummaryPath+"/classes/"+url.PathEscape("OEM"),
		nil,
		http.StatusOK,
	)
	assertJSONIntArrayContains(t, firstRemoval, "affected_product_ids", productID)
	assertJSONIntArrayAbsent(t, firstRemoval, "unbound_product_ids", productID)

	baseSummary = c.DoJSON(t, http.MethodGet, baseSummaryPath, nil, http.StatusOK)
	assertGlassSummaryClassAbsent(t, baseSummary, "OEM")
	variantSummary := c.DoJSON(t, http.MethodGet, variantSummaryPath, nil, http.StatusOK)
	requireGlassSummaryClassRow(t, variantSummary, "OEM")

	candidates := c.DoJSON(
		t,
		http.MethodGet,
		fmt.Sprintf("/api/vehicle-groups/%d/glasses/products", group.ID),
		nil,
		http.StatusOK,
	)
	assertCollectionContainsID(t, candidates, productID, false)

	secondRemoval := c.DoJSON(
		t,
		http.MethodDelete,
		variantSummaryPath+"/classes/"+url.PathEscape("OEM"),
		nil,
		http.StatusOK,
	)
	assertJSONIntArrayContains(t, secondRemoval, "unbound_product_ids", productID)

	candidates = c.DoJSON(
		t,
		http.MethodGet,
		fmt.Sprintf("/api/vehicle-groups/%d/glasses/products", group.ID),
		nil,
		http.StatusOK,
	)
	assertCollectionContainsID(t, candidates, productID, true)
}

func requireGlassSummaryClassRow(
	t *testing.T,
	summary map[string]any,
	productClassCode string,
) map[string]any {
	t.Helper()

	rows, ok := summary["rows"].([]any)
	if !ok {
		t.Fatalf("expected summary rows array, got %T", summary["rows"])
	}
	for _, rawRow := range rows {
		row, ok := rawRow.(map[string]any)
		if !ok {
			continue
		}
		if row["product_class_code"] == productClassCode {
			return row
		}
	}
	t.Fatalf("summary class %s not found: %#v", productClassCode, rows)
	return nil
}

func assertGlassSummaryClassAbsent(
	t *testing.T,
	summary map[string]any,
	productClassCode string,
) {
	t.Helper()

	rows, ok := summary["rows"].([]any)
	if !ok {
		t.Fatalf("expected summary rows array, got %T", summary["rows"])
	}
	for _, rawRow := range rows {
		row, ok := rawRow.(map[string]any)
		if ok && row["product_class_code"] == productClassCode {
			t.Fatalf("summary class %s is still present", productClassCode)
		}
	}
}

func summaryCell(
	t *testing.T,
	row map[string]any,
	columnCode string,
) string {
	t.Helper()

	cells, ok := row["cells"].(map[string]any)
	if !ok {
		t.Fatalf("expected summary cells object, got %T", row["cells"])
	}
	value, ok := cells[columnCode].(string)
	if !ok {
		t.Fatalf("expected summary cell %s to be a string, got %T", columnCode, cells[columnCode])
	}
	return value
}

func assertGlassSummaryCondition(
	t *testing.T,
	summary map[string]any,
	columnCode string,
	condition string,
) {
	t.Helper()

	items, ok := summary["conditions"].([]any)
	if !ok {
		t.Fatalf("expected summary conditions array, got %T", summary["conditions"])
	}
	for _, rawItem := range items {
		item, ok := rawItem.(map[string]any)
		if !ok || item["column_code"] != columnCode {
			continue
		}
		if item["condition"] != condition {
			t.Fatalf("unexpected condition for %s: %v", columnCode, item["condition"])
		}
		return
	}
	t.Fatalf("summary condition %s not found", columnCode)
}
