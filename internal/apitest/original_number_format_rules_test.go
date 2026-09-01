//go:build integration

package apitest

import (
	"fmt"
	"net/http"
	"strings"
	"testing"
)

func TestVehicleBrandOriginalNumberFormatRuleInitialValues(t *testing.T) {
	c := NewClient(t)
	c.Login(t)

	rows := fetchCollectionRows(t, c, "/api/vehicle-brand-original-number-format-rules", 500)
	var bmwSeven bool
	var gazManual bool
	expectedSeededBrands := map[string]bool{
		"Alpine":                    false,
		"Century":                   false,
		"Crown":                     false,
		"Cupra":                     false,
		"DS Automobiles":            false,
		"Jaecoo":                    false,
		"Li Auto":                   false,
		"UD Trucks / Nissan Diesel": false,
		"Volga":                     false,
	}
	for _, raw := range rows {
		row, ok := raw.(map[string]any)
		if !ok {
			continue
		}
		brand := referenceDescr(row["vehicle_brand"])
		for expected := range expectedSeededBrands {
			if strings.EqualFold(brand, expected) {
				expectedSeededBrands[expected] = true
			}
		}
		if strings.EqualFold(brand, "BMW") && row["match_pattern"] == "^(.)(...)(...)$" && row["replacement"] == "$1 $2 $3" {
			bmwSeven = true
		}
		if strings.EqualFold(brand, "GAZ") || strings.EqualFold(brand, "ГАЗ") {
			manual, _ := row["manual_only"].(bool)
			if manual {
				gazManual = true
			}
		}
	}
	if !bmwSeven {
		t.Fatal("BMW seven-character formatting rule was not returned")
	}
	if !gazManual {
		t.Fatal("GAZ manual-only formatting rule was not returned")
	}
	for brand, found := range expectedSeededBrands {
		if !found {
			t.Fatalf("formatting rule for seeded vehicle brand %q was not returned", brand)
		}
	}
}

func TestVehicleBrandOriginalNumberFormatRuleCRUD(t *testing.T) {
	c := NewClient(t)
	c.Login(t)
	brandID := createVehicleBrand(t, c, "ORIGINAL_NUMBER_RULE_BRAND")

	RunGeneratedKeyCRUD(t, c, GeneratedKeyCRUDCase{
		Name:     "vehicle brand original number format rule",
		BasePath: "/api/vehicle-brand-original-number-format-rules",
		CreateBody: map[string]any{
			"vehicle_brand_id": brandID,
			"match_pattern":    "^(.{3})(.{3})$",
			"replacement":      "$1-$2",
			"priority":         100,
			"description":      "test rule",
			"manual_only":      false,
			"is_active":        true,
		},
		UpdateBody:  map[string]any{"priority": 150, "description": "updated rule"},
		KeyFromBody: IDKey,
		CheckUpdated: func(t *testing.T, detail map[string]any) {
			if IntFromJSON(t, detail, "priority") != 150 {
				t.Fatalf("priority = %v", detail["priority"])
			}
			if detail["description"] != "updated rule" {
				t.Fatalf("description = %v", detail["description"])
			}
		},
	})
}

func TestVehicleBrandOriginalNumberFormatRuleRejectsInvalidRegex(t *testing.T) {
	c := NewClient(t)
	c.Login(t)
	brandID := createVehicleBrand(t, c, "ORIGINAL_NUMBER_INVALID_REGEX")
	c.DoJSON(t, http.MethodPost, "/api/vehicle-brand-original-number-format-rules", map[string]any{
		"vehicle_brand_id": brandID,
		"match_pattern":    "([",
		"replacement":      "$1",
		"priority":         100,
		"description":      "invalid",
		"manual_only":      false,
		"is_active":        true,
	}, http.StatusBadRequest)
}

func TestVehicleBrandOriginalNumberFormatRuleManualModeClearsAutomaticFields(t *testing.T) {
	c := NewClient(t)
	c.Login(t)
	brandID := createVehicleBrand(t, c, "ORIGINAL_NUMBER_MANUAL_RULE")

	created := c.DoJSON(t, http.MethodPost, "/api/vehicle-brand-original-number-format-rules", map[string]any{
		"vehicle_brand_id": brandID,
		"match_pattern":    "^(.{3})(.{3})$",
		"replacement":      "$1-$2",
		"priority":         100,
		"description":      "automatic",
		"manual_only":      false,
		"is_active":        true,
	}, http.StatusCreated)
	id := IntFromJSON(t, created, "id")
	t.Cleanup(func() { c.DeleteIgnore(t, fmt.Sprintf("/api/vehicle-brand-original-number-format-rules/%d", id)) })

	c.DoJSON(t, http.MethodPatch, fmt.Sprintf("/api/vehicle-brand-original-number-format-rules/%d", id), map[string]any{
		"manual_only": true,
	}, http.StatusOK)

	detail := c.DoJSON(t, http.MethodGet, fmt.Sprintf("/api/vehicle-brand-original-number-format-rules/%d", id), nil, http.StatusOK)
	if manual, _ := detail["manual_only"].(bool); !manual {
		t.Fatal("manual_only was not saved")
	}
	if detail["match_pattern"] != nil || detail["replacement"] != nil {
		t.Fatalf("manual rule kept automatic fields: %v / %v", detail["match_pattern"], detail["replacement"])
	}
}
