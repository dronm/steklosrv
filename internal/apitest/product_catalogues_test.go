//go:build integration

package apitest

import (
	"encoding/json"
	"fmt"
	"net/http"
	"net/url"
	"testing"
)

func TestProductBrandImportedValues(t *testing.T) {
	c := NewClient(t)
	c.Login(t)

	rows := fetchCollectionRows(t, c, "/api/product-brands", 500)
	expected := map[string]map[string]any{
		"AGC|laminated": {
			"name":                    "AGC Automotive",
			"brand_group_id":          1,
			"product_class_code_main": "OEM",
			"product_class_code_alt":  "ARG",
		},
		"AGC|tempered": {
			"name":                    "AGC Automotive",
			"brand_group_id":          1,
			"product_class_code_main": "OEM",
			"product_class_code_alt":  "ARG",
		},
		"Benson|laminated": {
			"name":                    "Benson Lamishield",
			"brand_group_id":          3,
			"product_class_code_main": "OM",
			"product_class_code_alt":  "ANL",
		},
		"Benson|tempered": {
			"name":                    "Benson Toughenlite",
			"brand_group_id":          3,
			"product_class_code_main": "OM",
			"product_class_code_alt":  "ANL",
		},
		"ОСС-кант|laminated": {
			"brand_group_id":          4,
			"product_class_code_main": "ANL",
			"product_class_code_alt":  nil,
		},
		"ОСС-кант|tempered": {
			"brand_group_id":          4,
			"product_class_code_main": "OEM",
			"product_class_code_alt":  "ARG",
		},
		"Olimpia|laminated": {
			"brand_group_id":          1,
			"product_class_code_main": "ARG",
			"product_class_code_alt":  nil,
		},
		"Olimpia|tempered": {
			"brand_group_id":          1,
			"product_class_code_main": "OEM",
			"product_class_code_alt":  "ARG",
		},
		"БОР|": {
			"brand_group_id": 2,
		},
		"FYG|": {
			"brand_group_id": 3,
		},
		"КМК|": {
			"brand_group_id": 4,
		},
		"Guardian|": {
			"name":           "Guardian Automotive",
			"brand_group_id": 1,
		},
	}

	found := make(map[string]bool, len(expected))
	for _, rawRow := range rows {
		row, ok := rawRow.(map[string]any)
		if !ok {
			continue
		}

		code, _ := row["code"].(string)
		glassType, _ := row["glass_manufacturing_type_code"].(string)
		key := code + "|" + glassType
		expectedFields, exists := expected[key]
		if !exists {
			continue
		}

		found[key] = true
		if IntFromJSON(t, row, "country_id") <= 0 {
			t.Fatalf("expected %s country_id to be positive, got %v", key, row["country_id"])
		}
		if IntFromJSON(t, row, "production_country_id") <= 0 {
			t.Fatalf(
				"expected %s production_country_id to be positive, got %v",
				key,
				row["production_country_id"],
			)
		}

		for field, expectedValue := range expectedFields {
			actualValue := row[field]
			if field == "brand_group_id" {
				actualValue = IntFromJSON(t, row, field)
			}
			if actualValue != expectedValue {
				t.Fatalf(
					"expected imported product brand %s field %s=%v, got %v",
					key,
					field,
					expectedValue,
					actualValue,
				)
			}
		}
	}

	for key := range expected {
		if !found[key] {
			t.Fatalf("expected imported product brand %q", key)
		}
	}
}

func TestProductClassImportedValues(t *testing.T) {
	c := NewClient(t)
	c.Login(t)

	rows := fetchCollectionRows(t, c, "/api/product-classes", 100)
	expected := map[string]int{
		"OEM": 10,
		"ARG": 20,
		"OM":  30,
		"ANL": 40,
	}
	found := make(map[string]bool, len(expected))

	for _, rawRow := range rows {
		row, ok := rawRow.(map[string]any)
		if !ok {
			continue
		}

		code, _ := row["code"].(string)
		expectedOrder, exists := expected[code]
		if !exists {
			continue
		}

		if IntFromJSON(t, row, "summary_sort_order") != expectedOrder {
			t.Fatalf(
				"expected product class %s summary_sort_order=%d, got %v",
				code,
				expectedOrder,
				row["summary_sort_order"],
			)
		}
		found[code] = true
	}

	for code := range expected {
		if !found[code] {
			t.Fatalf("expected imported product class %q", code)
		}
	}
}

func TestProductBrandCRUD(t *testing.T) {
	c := NewClient(t)
	c.Login(t)

	countryID := createCountry(t, c, "PRODUCT_BRAND_COUNTRY")
	productionCountryID := createCountry(t, c, "PRODUCT_BRAND_PRODUCTION_COUNTRY")
	glassManufacturingTypeCode := createCodeNameReference(
		t,
		c,
		"/api/glass-manufacturing-types",
		"PRODUCT_BRAND_MANUFACTURING",
	)
	productClassCodeMain := createProductClassCode(t, c, "PRODUCT_BRAND_CLASS_MAIN")
	productClassCodeAlt := createProductClassCode(t, c, "PRODUCT_BRAND_CLASS_ALT")

	RunGeneratedKeyCRUD(t, c, GeneratedKeyCRUDCase{
		Name:     "product brand",
		BasePath: "/api/product-brands",
		CreateBody: map[string]any{
			"code":                          TestID("PRODUCT_BRAND"),
			"name":                          "Integration test brand",
			"country_id":                    countryID,
			"production_company":            "Integration production company",
			"production_country_id":         productionCountryID,
			"brand_group_id":                2,
			"glass_manufacturing_type_code": glassManufacturingTypeCode,
			"product_class_code_main":       productClassCodeMain,
			"product_class_code_alt":        productClassCodeAlt,
			"is_active":                     true,
		},
		UpdateBody: map[string]any{
			"name":               "Updated integration test brand",
			"production_company": "Updated integration production company",
			"brand_group_id":     4,
			"is_active":          false,
		},
		KeyFromBody: IDKey,
		CheckCreated: func(t *testing.T, detail map[string]any) {
			t.Helper()

			if IntFromJSON(t, detail, "country_id") != countryID {
				t.Fatalf("expected country_id=%d, got %v", countryID, detail["country_id"])
			}
			if IntFromJSON(t, detail, "production_country_id") != productionCountryID {
				t.Fatalf(
					"expected production_country_id=%d, got %v",
					productionCountryID,
					detail["production_country_id"],
				)
			}
			if IntFromJSON(t, detail, "brand_group_id") != 2 {
				t.Fatalf("expected brand_group_id=2, got %v", detail["brand_group_id"])
			}
			if detail["production_company"] != "Integration production company" {
				t.Fatalf("unexpected production_company: %v", detail["production_company"])
			}
			if detail["glass_manufacturing_type_code"] != glassManufacturingTypeCode {
				t.Fatalf(
					"expected glass_manufacturing_type_code=%q, got %v",
					glassManufacturingTypeCode,
					detail["glass_manufacturing_type_code"],
				)
			}
			if detail["product_class_code_main"] != productClassCodeMain {
				t.Fatalf(
					"expected product_class_code_main=%q, got %v",
					productClassCodeMain,
					detail["product_class_code_main"],
				)
			}
			if detail["product_class_code_alt"] != productClassCodeAlt {
				t.Fatalf(
					"expected product_class_code_alt=%q, got %v",
					productClassCodeAlt,
					detail["product_class_code_alt"],
				)
			}
		},
		CheckUpdated: func(t *testing.T, detail map[string]any) {
			t.Helper()

			if detail["name"] != "Updated integration test brand" {
				t.Fatalf("expected updated product brand name, got %v", detail["name"])
			}
			if detail["production_company"] != "Updated integration production company" {
				t.Fatalf("unexpected updated production_company: %v", detail["production_company"])
			}
			if IntFromJSON(t, detail, "brand_group_id") != 4 {
				t.Fatalf("expected updated brand_group_id=4, got %v", detail["brand_group_id"])
			}
			if detail["is_active"] != false {
				t.Fatalf("expected product brand is_active=false, got %v", detail["is_active"])
			}
		},
	})
}

func TestProductClassCRUD(t *testing.T) {
	c := NewClient(t)
	c.Login(t)

	RunGeneratedKeyCRUD(t, c, GeneratedKeyCRUDCase{
		Name:     "product class",
		BasePath: "/api/product-classes",
		CreateBody: map[string]any{
			"code":               TestID("PRODUCT_CLASS"),
			"name":               "Integration test class",
			"description":        "Created by integration test",
			"summary_sort_order": 9100,
			"is_active":          true,
		},
		UpdateBody: map[string]any{
			"name":               "Updated integration test class",
			"summary_sort_order": 9200,
			"is_active":          false,
		},
		KeyFromBody: IDKey,
		CheckUpdated: func(t *testing.T, detail map[string]any) {
			t.Helper()

			if detail["name"] != "Updated integration test class" {
				t.Fatalf("expected updated product class name, got %v", detail["name"])
			}
			if IntFromJSON(t, detail, "summary_sort_order") != 9200 {
				t.Fatalf(
					"expected product class summary_sort_order=9200, got %v",
					detail["summary_sort_order"],
				)
			}
			if detail["is_active"] != false {
				t.Fatalf("expected product class is_active=false, got %v", detail["is_active"])
			}
		},
	})
}

func createProductBrand(t *testing.T, c *Client, prefix string) int {
	t.Helper()

	countryID := createCountry(t, c, prefix+"_COUNTRY")
	productionCountryID := createCountry(t, c, prefix+"_PRODUCTION_COUNTRY")
	glassManufacturingTypeCode := createCodeNameReference(
		t,
		c,
		"/api/glass-manufacturing-types",
		prefix+"_MANUFACTURING",
	)
	productClassCodeMain := createProductClassCode(t, c, prefix+"_CLASS_MAIN")
	productClassCodeAlt := createProductClassCode(t, c, prefix+"_CLASS_ALT")

	created := c.DoJSON(t, http.MethodPost, "/api/product-brands", map[string]any{
		"code":                          TestID(prefix),
		"name":                          TestID(prefix),
		"country_id":                    countryID,
		"production_company":            TestID(prefix + "_COMPANY"),
		"production_country_id":         productionCountryID,
		"brand_group_id":                1,
		"glass_manufacturing_type_code": glassManufacturingTypeCode,
		"product_class_code_main":       productClassCodeMain,
		"product_class_code_alt":        productClassCodeAlt,
		"is_active":                     true,
	}, http.StatusCreated)
	id := IntFromJSON(t, created, "id")
	t.Cleanup(func() {
		c.DeleteIgnore(t, fmt.Sprintf("/api/product-brands/%d", id))
	})

	return id
}

func createCountry(t *testing.T, c *Client, prefix string) int {
	t.Helper()

	created := c.DoJSON(t, http.MethodPost, "/api/countries", map[string]any{
		"name": TestID(prefix),
	}, http.StatusCreated)
	id := IntFromJSON(t, created, "id")
	t.Cleanup(func() {
		c.DeleteIgnore(t, fmt.Sprintf("/api/countries/%d", id))
	})

	return id
}

func createProductClassCode(t *testing.T, c *Client, prefix string) string {
	t.Helper()

	code := TestID(prefix)
	created := c.DoJSON(t, http.MethodPost, "/api/product-classes", map[string]any{
		"code":               code,
		"name":               TestID(prefix + "_NAME"),
		"summary_sort_order": 1000,
		"is_active":          true,
	}, http.StatusCreated)
	id := IntFromJSON(t, created, "id")
	t.Cleanup(func() {
		c.DeleteIgnore(t, fmt.Sprintf("/api/product-classes/%d", id))
	})

	return code
}

func fetchCollectionRows(t *testing.T, c *Client, basePath string, count int) []any {
	t.Helper()

	params, err := json.Marshal(map[string]any{
		"from":  0,
		"count": count,
	})
	if err != nil {
		t.Fatalf("marshal collection params for %s: %v", basePath, err)
	}

	collection := c.DoJSON(
		t,
		http.MethodGet,
		basePath+"?params="+url.QueryEscape(string(params)),
		nil,
		http.StatusOK,
	)
	rows, ok := collection["rows"].([]any)
	if !ok {
		t.Fatalf("expected %s rows array, got %T", basePath, collection["rows"])
	}

	return rows
}
