//go:build integration

package apitest

import (
	"encoding/json"
	"fmt"
	"net/http"
	"net/url"
	"testing"
)

const testProductSource = "agc_catalogue"

type productTestReferences struct {
	ProductBrandID              int
	ProductClassCodeMain        string
	ProductClassCodeAlt         string
	SupplierID                  int
	ProductKindID               int
	FeatureCode                 string
	GlassManufacturingTypeCode  string
	GlassMountTypeCode          string
	VehicleSteeringPositionCode string
	GlassColorID                int
	SunStripColorID             int
	GlassChangeCode             string
}

func TestProductCRUD(t *testing.T) {
	c := NewClient(t)
	c.Login(t)

	refs := createProductTestReferences(t, c, "PRODUCT", 0)
	eurocode := TestID("EUROCODE")
	articleNum := TestID("ARTICLE")

	RunGeneratedKeyCRUD(t, c, GeneratedKeyCRUDCase{
		Name:     "product",
		BasePath: "/api/products",
		CreateBody: map[string]any{
			"product_source":      testProductSource,
			"product_source_code": articleNum,
			"eurocode":            eurocode,
			"article_num":         articleNum,
			"product_brand_id":    refs.ProductBrandID,
			"product_class":       productTestClassList(refs),
			"supplier_id":         refs.SupplierID,
			"features": []map[string]any{
				{
					"glass_feature_code": refs.FeatureCode,
					"value":              true,
				},
			},
			"description":                    "Integration test product",
			"product_kind_id":                refs.ProductKindID,
			"glass_manufacturing_type_code":  refs.GlassManufacturingTypeCode,
			"glass_mount_type_code":          refs.GlassMountTypeCode,
			"product_width":                  1430,
			"product_height":                 920,
			"product_weight":                 14500,
			"vehicle_steering_position_code": refs.VehicleSteeringPositionCode,
			"glass_color_id":                 refs.GlassColorID,
			"sun_strip_color_id":             refs.SunStripColorID,
			"source_tech_data":               "source technical data",
			"source_features":                "source feature text",
			"eurocode_features":              "eurocode options",
			"glass_change_code":              refs.GlassChangeCode,
			"sens_camera_window":             true,
			"is_active":                      true,
		},
		UpdateBody: map[string]any{
			"description":        "Updated integration test product",
			"product_width":      1440,
			"product_height":     930,
			"product_weight":     14600,
			"source_tech_data":   "updated technical data",
			"sens_camera_window": false,
			"is_active":          false,
		},
		KeyFromBody: IDKey,
		CheckCreated: func(t *testing.T, detail map[string]any) {
			t.Helper()

			if detail["product_source"] != testProductSource {
				t.Fatalf("expected product_source=%q, got %v", testProductSource, detail["product_source"])
			}
			if detail["product_source_code"] != articleNum {
				t.Fatalf("expected product_source_code=%q, got %v", articleNum, detail["product_source_code"])
			}
			if detail["eurocode"] != eurocode {
				t.Fatalf("expected eurocode %q, got %v", eurocode, detail["eurocode"])
			}
			if detail["article_num"] != articleNum {
				t.Fatalf("expected article_num %q, got %v", articleNum, detail["article_num"])
			}
			if IntFromJSON(t, detail, "product_brand_id") != refs.ProductBrandID {
				t.Fatalf("expected product_brand_id=%d, got %v", refs.ProductBrandID, detail["product_brand_id"])
			}
			if IntFromJSON(t, detail, "supplier_id") != refs.SupplierID {
				t.Fatalf("expected supplier_id=%d, got %v", refs.SupplierID, detail["supplier_id"])
			}
			assertProductTestClassList(t, detail, refs)
			if IntFromJSON(t, detail, "product_kind_id") != refs.ProductKindID {
				t.Fatalf("expected product_kind_id=%d, got %v", refs.ProductKindID, detail["product_kind_id"])
			}
			if detail["glass_manufacturing_type_code"] != refs.GlassManufacturingTypeCode {
				t.Fatalf("expected glass manufacturing type %q, got %v", refs.GlassManufacturingTypeCode, detail["glass_manufacturing_type_code"])
			}
			if detail["glass_mount_type_code"] != refs.GlassMountTypeCode {
				t.Fatalf("expected glass mount type %q, got %v", refs.GlassMountTypeCode, detail["glass_mount_type_code"])
			}
			if IntFromJSON(t, detail, "glass_color_id") != refs.GlassColorID {
				t.Fatalf("expected glass color id %d, got %v", refs.GlassColorID, detail["glass_color_id"])
			}
			if detail["glass_change_code"] != refs.GlassChangeCode {
				t.Fatalf("expected glass change %q, got %v", refs.GlassChangeCode, detail["glass_change_code"])
			}

			features, ok := detail["features"].([]any)
			if !ok || len(features) != 1 {
				t.Fatalf("expected one feature, got %v", detail["features"])
			}
			feature, ok := features[0].(map[string]any)
			if !ok || feature["glass_feature_code"] != refs.FeatureCode {
				t.Fatalf("expected feature code %q, got %v", refs.FeatureCode, features[0])
			}
		},
		CheckUpdated: func(t *testing.T, detail map[string]any) {
			t.Helper()

			if detail["article_num"] != articleNum {
				t.Fatalf("expected source article_num to remain %q, got %v", articleNum, detail["article_num"])
			}
			if detail["description"] != "Updated integration test product" {
				t.Fatalf("expected updated description, got %v", detail["description"])
			}
			if IntFromJSON(t, detail, "product_width") != 1440 {
				t.Fatalf("expected product_width=1440, got %v", detail["product_width"])
			}
			if detail["sens_camera_window"] != false {
				t.Fatalf("expected sens_camera_window=false, got %v", detail["sens_camera_window"])
			}
			if detail["is_active"] != false {
				t.Fatalf("expected is_active=false, got %v", detail["is_active"])
			}
		},
	})
}

func TestProductFilterByKind(t *testing.T) {
	c := NewClient(t)
	c.Login(t)

	windshieldKindID := createProductKind(t, c, "PRODUCT_KIND_WINDSHIELD")
	rearGlassKindID := createProductKind(t, c, "PRODUCT_KIND_REAR")
	windshieldProductID := createProductWithKind(t, c, "PRODUCT_WINDSHIELD", windshieldKindID)
	rearGlassProductID := createProductWithKind(t, c, "PRODUCT_REAR", rearGlassKindID)

	params, err := json.Marshal(map[string]any{
		"from":  0,
		"count": 100,
		"filter": []any{
			map[string]any{
				"f": map[string]any{
					"product_kind_id": map[string]any{
						"o": "eq",
						"v": windshieldKindID,
					},
				},
			},
		},
	})
	if err != nil {
		t.Fatalf("marshal product filter params: %v", err)
	}

	collection := c.DoJSON(
		t,
		http.MethodGet,
		"/api/products?params="+url.QueryEscape(string(params)),
		nil,
		http.StatusOK,
	)
	rows, ok := collection["rows"].([]any)
	if !ok {
		t.Fatalf("expected product rows array, got %T", collection["rows"])
	}

	foundWindshield := false
	for _, rawRow := range rows {
		row, ok := rawRow.(map[string]any)
		if !ok {
			continue
		}

		id := IntFromJSON(t, row, "id")
		if id == rearGlassProductID {
			t.Fatalf("filter by product_kind_id returned product %d of another kind", rearGlassProductID)
		}
		if id == windshieldProductID {
			foundWindshield = true
			if IntFromJSON(t, row, "product_kind_id") != windshieldKindID {
				t.Fatalf("expected product_kind_id=%d, got %v", windshieldKindID, row["product_kind_id"])
			}
		}
	}

	if !foundWindshield {
		t.Fatalf("filtered product %d was not returned", windshieldProductID)
	}
}

func createProduct(t *testing.T, c *Client, prefix string) int {
	t.Helper()

	productKindID := createProductKind(t, c, prefix+"_KIND")

	return createProductWithKind(t, c, prefix, productKindID)
}

func createProductWithKind(t *testing.T, c *Client, prefix string, productKindID int) int {
	t.Helper()

	refs := createProductTestReferences(t, c, prefix, productKindID)
	created := c.DoJSON(t, http.MethodPost, "/api/products", map[string]any{
		"product_source":      testProductSource,
		"product_source_code": TestID(prefix + "_SOURCE_CODE"),
		"eurocode":            TestID(prefix + "_EUROCODE"),
		"article_num":         TestID(prefix + "_ARTICLE"),
		"product_brand_id":    refs.ProductBrandID,
		"product_class":       productTestClassList(refs),
		"supplier_id":         refs.SupplierID,
		"features": []map[string]any{
			{
				"glass_feature_code": refs.FeatureCode,
				"value":              true,
			},
		},
		"description":                   TestID(prefix),
		"product_kind_id":               refs.ProductKindID,
		"glass_manufacturing_type_code": refs.GlassManufacturingTypeCode,
		"glass_mount_type_code":         refs.GlassMountTypeCode,
		"glass_color_id":                refs.GlassColorID,
		"glass_change_code":             refs.GlassChangeCode,
		"sens_camera_window":            false,
		"is_active":                     true,
	}, http.StatusCreated)
	id := IntFromJSON(t, created, "id")
	t.Cleanup(func() {
		c.DeleteIgnore(t, fmt.Sprintf("/api/products/%d", id))
	})

	return id
}

func createProductTestReferences(
	t *testing.T,
	c *Client,
	prefix string,
	productKindID int,
) productTestReferences {
	t.Helper()

	if productKindID == 0 {
		productKindID = createProductKind(t, c, prefix+"_KIND")
	}

	productBrandID := createProductBrand(t, c, prefix+"_BRAND")
	productBrand := c.DoJSON(
		t,
		http.MethodGet,
		fmt.Sprintf("/api/product-brands/%d", productBrandID),
		nil,
		http.StatusOK,
	)
	productBrandGroupID := IntFromJSON(t, productBrand, "brand_group_id")

	return productTestReferences{
		ProductBrandID:              productBrandID,
		ProductClassCodeMain:        StringFromJSON(t, productBrand, "product_class_code_main"),
		ProductClassCodeAlt:         StringFromJSON(t, productBrand, "product_class_code_alt"),
		SupplierID:                  createSupplier(t, c, prefix+"_SUPPLIER"),
		ProductKindID:               productKindID,
		FeatureCode:                 createGlassFeature(t, c, prefix+"_FEATURE"),
		GlassManufacturingTypeCode:  createCodeNameReference(t, c, "/api/glass-manufacturing-types", prefix+"_MANUFACTURING"),
		GlassMountTypeCode:          createCodeNameReference(t, c, "/api/glass-mount-types", prefix+"_MOUNT"),
		VehicleSteeringPositionCode: createCodeNameReference(t, c, "/api/vehicle-steering-positions", prefix+"_STEERING"),
		GlassColorID:                createGlassColor(t, c, prefix+"_COLOR", productBrandGroupID, "A"),
		SunStripColorID:             createSunStripColor(t, c, prefix+"_SUN_STRIP", productBrandGroupID, "A"),
		GlassChangeCode:             createCodeNameReference(t, c, "/api/glass-changes", prefix+"_CHANGE"),
	}
}

func productTestClassList(refs productTestReferences) []map[string]any {
	return []map[string]any{
		{
			"is_selected": true,
			"code":        refs.ProductClassCodeMain,
		},
		{
			"is_selected": false,
			"code":        refs.ProductClassCodeAlt,
		},
	}
}

func assertProductTestClassList(
	t *testing.T,
	detail map[string]any,
	refs productTestReferences,
) {
	t.Helper()

	rawClasses, ok := detail["product_class"].([]any)
	if !ok {
		t.Fatalf("expected product_class to be an array, got %T", detail["product_class"])
	}
	if len(rawClasses) != 2 {
		t.Fatalf("expected two product classes, got %v", detail["product_class"])
	}

	wantSelected := map[string]bool{
		refs.ProductClassCodeMain: true,
		refs.ProductClassCodeAlt:  false,
	}
	for _, rawClass := range rawClasses {
		class, ok := rawClass.(map[string]any)
		if !ok {
			t.Fatalf("expected product class object, got %T", rawClass)
		}

		code, ok := class["code"].(string)
		if !ok {
			t.Fatalf("expected product class code to be a string, got %T", class["code"])
		}

		want, exists := wantSelected[code]
		if !exists {
			t.Fatalf("unexpected product class code %q", code)
		}

		selected, ok := class["is_selected"].(bool)
		if !ok {
			t.Fatalf("expected is_selected for class %q to be boolean, got %T", code, class["is_selected"])
		}
		if selected != want {
			t.Fatalf("expected class %q is_selected=%t, got %t", code, want, selected)
		}

		delete(wantSelected, code)
	}

	if len(wantSelected) != 0 {
		t.Fatalf("missing product classes: %v", wantSelected)
	}
}

func createSupplier(t *testing.T, c *Client, prefix string) int {
	t.Helper()

	created := c.DoJSON(t, http.MethodPost, "/api/suppliers", map[string]any{
		"name": TestID(prefix),
	}, http.StatusCreated)
	id := IntFromJSON(t, created, "id")
	t.Cleanup(func() {
		c.DeleteIgnore(t, fmt.Sprintf("/api/suppliers/%d", id))
	})

	return id
}

func createCodeNameReference(t *testing.T, c *Client, basePath string, prefix string) string {
	t.Helper()

	code := TestID(prefix)
	c.DoJSON(t, http.MethodPost, basePath, map[string]any{
		"code": code,
		"name": TestID(prefix + "_NAME"),
	}, http.StatusCreated)
	t.Cleanup(func() {
		c.DeleteIgnore(t, basePath+"/"+url.PathEscape(code))
	})

	return code
}

func createGlassColor(
	t *testing.T,
	c *Client,
	prefix string,
	productGroupID int,
	eurocodeGlassTypeCode string,
) int {
	t.Helper()

	code := TestID(prefix)
	created := c.DoJSON(t, http.MethodPost, "/api/glass-colors", map[string]any{
		"code":                     code,
		"product_group_id":         productGroupID,
		"eurocode_glass_type_code": eurocodeGlassTypeCode,
		"name":                     TestID(prefix + "_NAME"),
	}, http.StatusCreated)
	id := IntFromJSON(t, created, "id")
	t.Cleanup(func() {
		c.DeleteIgnore(t, fmt.Sprintf("/api/glass-colors/%d", id))
	})

	return id
}

func createGlassFeature(t *testing.T, c *Client, prefix string) string {
	t.Helper()

	code := TestID(prefix)
	c.DoJSON(t, http.MethodPost, "/api/glass-features", map[string]any{
		"code":               code,
		"name_short":         TestID(prefix + "_SHORT"),
		"name":               TestID(prefix + "_NAME"),
		"description":        TestID(prefix + "_DESCRIPTION"),
		"summary_section":    "option",
		"summary_sort_order": 1000,
	}, http.StatusCreated)
	t.Cleanup(func() {
		c.DeleteIgnore(t, "/api/glass-features/"+url.PathEscape(code))
	})

	return code
}

func createSunStripColor(
	t *testing.T,
	c *Client,
	prefix string,
	productBrandGroupID int,
	eurocodeGlassTypeCode string,
) int {
	t.Helper()

	code := TestID(prefix)
	created := c.DoJSON(t, http.MethodPost, "/api/sun-strip-colors", map[string]any{
		"code":                     code,
		"product_brand_group_id":   productBrandGroupID,
		"eurocode_glass_type_code": eurocodeGlassTypeCode,
		"name":                     TestID(prefix + "_NAME"),
		"name_short":               TestID(prefix + "_SHORT"),
		"marketplace_name":         TestID(prefix + "_MARKETPLACE"),
	}, http.StatusCreated)
	id := IntFromJSON(t, created, "id")
	t.Cleanup(func() {
		c.DeleteIgnore(t, fmt.Sprintf("/api/sun-strip-colors/%d", id))
	})

	return id
}

func StringSliceFromJSON(t *testing.T, data map[string]any, key string) []string {
	t.Helper()

	rawValue, ok := data[key]
	if !ok {
		t.Fatalf("expected key %q in JSON object", key)
	}

	rawItems, ok := rawValue.([]any)
	if !ok {
		t.Fatalf("expected %q to be an array, got %T", key, rawValue)
	}

	items := make([]string, 0, len(rawItems))
	for index, rawItem := range rawItems {
		item, ok := rawItem.(string)
		if !ok {
			t.Fatalf("expected %q item %d to be a string, got %T", key, index, rawItem)
		}
		items = append(items, item)
	}

	return items
}

func TestProductOverrideStateWithoutParsedCandidate(t *testing.T) {
	c := NewClient(t)
	c.Login(t)

	productID := createProduct(t, c, "PRODUCT_OVERRIDE_STATE")
	description := TestID("PRODUCT_OVERRIDE_DESCRIPTION")

	c.DoJSON(
		t,
		http.MethodPatch,
		fmt.Sprintf("/api/products/%d", productID),
		map[string]any{"description": description},
		http.StatusOK,
	)

	state := c.DoJSON(
		t,
		http.MethodGet,
		fmt.Sprintf("/api/products/%d/override-state", productID),
		nil,
		http.StatusOK,
	)
	if state["has_parsed_candidate"] != false {
		t.Fatalf("expected no parsed candidate, got %v", state["has_parsed_candidate"])
	}
	if state["parsed_candidate"] != nil {
		t.Fatalf("expected parsed_candidate=null, got %v", state["parsed_candidate"])
	}

	rawOverrides, ok := state["field_overrides"].([]any)
	if !ok {
		t.Fatalf("expected field_overrides array, got %T", state["field_overrides"])
	}
	foundDescription := false
	for _, rawOverride := range rawOverrides {
		override, ok := rawOverride.(map[string]any)
		if !ok {
			continue
		}
		if override["field_name"] != "description" {
			continue
		}
		foundDescription = true
		if override["value"] != description {
			t.Fatalf("expected description override %q, got %v", description, override["value"])
		}
	}
	if !foundDescription {
		t.Fatalf("description override was not returned: %v", rawOverrides)
	}
}
