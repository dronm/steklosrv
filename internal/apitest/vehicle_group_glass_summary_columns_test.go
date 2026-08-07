//go:build integration

package apitest

import (
	"net/http"
	"testing"
)

func TestVehicleGroupGlassSummaryColumnInitialValues(t *testing.T) {
	c := NewClient(t)
	c.Login(t)

	rows := fetchCollectionRows(t, c, "/api/vehicle-group-glass-summary-columns", 100)
	expected := map[string]struct {
		Label           string
		SortOrder       int
		IsConditionable bool
	}{
		"product_class":     {Label: "ОТК", SortOrder: 10, IsConditionable: false},
		"eurocode":          {Label: "еврокод", SortOrder: 20, IsConditionable: false},
		"acoustic":          {Label: "акустик", SortOrder: 30, IsConditionable: true},
		"protection":        {Label: "защита", SortOrder: 40, IsConditionable: true},
		"projection":        {Label: "проекция", SortOrder: 50, IsConditionable: true},
		"sun_strip":         {Label: "полоса", SortOrder: 60, IsConditionable: true},
		"steering":          {Label: "руль", SortOrder: 70, IsConditionable: true},
		"rain_light_sensor": {Label: "ДД", SortOrder: 80, IsConditionable: true},
		"humidity_sensor":   {Label: "ДЗ", SortOrder: 90, IsConditionable: true},
		"camera_count":      {Label: "камера", SortOrder: 100, IsConditionable: true},
		"camera_heat":       {Label: "ОК", SortOrder: 110, IsConditionable: true},
		"wiper_heat":        {Label: "ОЩ", SortOrder: 120, IsConditionable: true},
		"full_heat":         {Label: "ПО", SortOrder: 130, IsConditionable: true},
		"antennas":          {Label: "антенны", SortOrder: 140, IsConditionable: true},
		"brand":             {Label: "бренд", SortOrder: 150, IsConditionable: false},
		"article_num":       {Label: "артикул", SortOrder: 160, IsConditionable: false},
	}

	found := make(map[string]bool, len(expected))
	for _, rawRow := range rows {
		row, ok := rawRow.(map[string]any)
		if !ok {
			continue
		}

		code, _ := row["code"].(string)
		expectedRow, exists := expected[code]
		if !exists {
			continue
		}

		if row["label"] != expectedRow.Label {
			t.Fatalf("expected summary column %s label=%q, got %v", code, expectedRow.Label, row["label"])
		}
		if IntFromJSON(t, row, "sort_order") != expectedRow.SortOrder {
			t.Fatalf(
				"expected summary column %s sort_order=%d, got %v",
				code,
				expectedRow.SortOrder,
				row["sort_order"],
			)
		}
		if row["is_conditionable"] != expectedRow.IsConditionable {
			t.Fatalf(
				"expected summary column %s is_conditionable=%t, got %v",
				code,
				expectedRow.IsConditionable,
				row["is_conditionable"],
			)
		}
		found[code] = true
	}

	for code := range expected {
		if !found[code] {
			t.Fatalf("expected vehicle-group glass summary column %q", code)
		}
	}
}

func TestVehicleGroupGlassSummaryColumnCRUD(t *testing.T) {
	c := NewClient(t)
	c.Login(t)

	code := TestID("glass_summary_column")
	RunCRUD(t, c, CRUDCase{
		Name:     "vehicle-group glass summary column",
		BasePath: "/api/vehicle-group-glass-summary-columns",
		Key:      code,
		CreateBody: map[string]any{
			"code":             code,
			"label":            "Test summary column",
			"sort_order":       9900,
			"is_conditionable": true,
		},
		UpdateBody: map[string]any{
			"label":            "Updated summary column",
			"sort_order":       9910,
			"is_conditionable": false,
		},
		CheckCreated: func(t *testing.T, detail map[string]any) {
			t.Helper()

			if detail["label"] != "Test summary column" {
				t.Fatalf("expected created summary column label, got %v", detail["label"])
			}
		},
		CheckUpdated: func(t *testing.T, detail map[string]any) {
			t.Helper()

			if detail["label"] != "Updated summary column" {
				t.Fatalf("expected updated summary column label, got %v", detail["label"])
			}
			if IntFromJSON(t, detail, "sort_order") != 9910 {
				t.Fatalf("expected updated sort_order=9910, got %v", detail["sort_order"])
			}
			if detail["is_conditionable"] != false {
				t.Fatalf("expected updated is_conditionable=false, got %v", detail["is_conditionable"])
			}
		},
	})

	c.DoJSON(t, http.MethodGet, "/api/vehicle-group-glass-summary-columns", nil, http.StatusOK)
}
