//go:build integration

package apitest

import (
	"fmt"
	"net/http"
	"testing"
)

func TestProductOriginalNumberFormattingCRUD(t *testing.T) {
	c := NewClient(t)
	c.Login(t)
	productID := createProduct(t, c, "PRODUCT_ORIGINAL_NUMBER")
	brandID := createVehicleBrand(t, c, "PRODUCT_ORIGINAL_NUMBER_VEHICLE_BRAND")

	rule := c.DoJSON(t, http.MethodPost, "/api/vehicle-brand-original-number-format-rules", map[string]any{
		"vehicle_brand_id": brandID,
		"match_pattern":    "^(.{3})(.{3})$",
		"replacement":      "$1-$2",
		"priority":         100,
		"description":      "integration test rule",
		"manual_only":      false,
		"is_active":        true,
	}, http.StatusCreated)
	ruleID := IntFromJSON(t, rule, "id")
	t.Cleanup(func() { c.DeleteIgnore(t, fmt.Sprintf("/api/vehicle-brand-original-number-format-rules/%d", ruleID)) })

	created := c.DoJSON(t, http.MethodPost, "/api/product-original-numbers", map[string]any{
		"product_id":       productID,
		"vehicle_brand_id": brandID,
		"article_num":      " ab-c.def ",
		"is_primary":       false,
		"sort_order":       10,
	}, http.StatusCreated)
	id := IntFromJSON(t, created, "id")
	t.Cleanup(func() { c.DeleteIgnore(t, fmt.Sprintf("/api/product-original-numbers/%d", id)) })

	detail := c.DoJSON(t, http.MethodGet, fmt.Sprintf("/api/product-original-numbers/%d", id), nil, http.StatusOK)
	if detail["article_num"] != "ABCDEF" {
		t.Fatalf("article_num = %v, want ABCDEF", detail["article_num"])
	}
	if detail["article_num_formatted"] != "ABC-DEF" {
		t.Fatalf("formatted = %v, want ABC-DEF", detail["article_num_formatted"])
	}
	if primary, _ := detail["is_primary"].(bool); !primary {
		t.Fatal("first original number should become primary")
	}
	if IntFromJSON(t, detail, "format_rule_id") != ruleID {
		t.Fatalf("format_rule_id = %v, want %d", detail["format_rule_id"], ruleID)
	}

	c.DoJSON(t, http.MethodPost, "/api/product-original-numbers", map[string]any{
		"product_id":       productID,
		"vehicle_brand_id": brandID,
		"article_num":      "ABC-DEF",
		"is_primary":       false,
		"sort_order":       20,
	}, http.StatusBadRequest)

	c.DoJSON(t, http.MethodPatch, fmt.Sprintf("/api/product-original-numbers/%d", id), map[string]any{
		"article_num": "xyz 123",
	}, http.StatusOK)
	detail = c.DoJSON(t, http.MethodGet, fmt.Sprintf("/api/product-original-numbers/%d", id), nil, http.StatusOK)
	if detail["article_num"] != "XYZ123" || detail["article_num_formatted"] != "XYZ-123" {
		t.Fatalf("updated original number = %v / %v", detail["article_num"], detail["article_num_formatted"])
	}

	c.DoJSON(t, http.MethodPatch, fmt.Sprintf("/api/product-original-numbers/%d", id), map[string]any{
		"article_num": "unmatched",
	}, http.StatusOK)
	detail = c.DoJSON(t, http.MethodGet, fmt.Sprintf("/api/product-original-numbers/%d", id), nil, http.StatusOK)
	if detail["article_num"] != "UNMATCHED" || detail["article_num_formatted"] != "UNMATCHED" {
		t.Fatalf("unmatched original number = %v / %v", detail["article_num"], detail["article_num_formatted"])
	}
	if detail["format_rule_id"] != nil {
		t.Fatalf("unmatched format_rule_id = %v, want nil", detail["format_rule_id"])
	}
}
