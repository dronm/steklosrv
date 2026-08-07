//go:build integration

package apitest

import (
	"encoding/json"
	"fmt"
	"hash/fnv"
	"net/http"
	"net/url"
	"testing"
)

func TestVehicleGroupGlassDistributionWorkflow(t *testing.T) {
	c := NewClient(t)
	c.Login(t)

	eurocodePrefix := vehicleGroupGlassTestEurocodePrefix(t)
	group := createVehicleGroupWithBase(t, c, "glass_distribution_group")
	c.DoJSON(t, http.MethodPatch, fmt.Sprintf("/api/vehicle-groups/%d", group.ID), map[string]any{
		"eurocode": eurocodePrefix,
	}, http.StatusOK)

	baseBodyID := createVehicleGroupBodyForVariant(
		t,
		c,
		group.BaseVariantID,
		"glass_distribution_base_body",
	)

	regionCode := createVehicleRegionCatalogueItem(t, c, "glass_distribution_variant_region")
	variantArticleNum := TestID("glass_distribution_variant_article")
	variant := c.DoJSON(t, http.MethodPost, "/api/vehicle-group-variants", map[string]any{
		"vehicle_group_id": group.ID,
		"article_num":      variantArticleNum,
		"is_base":          false,
		"year_from":        2021,
		"year_to":          2025,
		"region_code":      regionCode,
		"restyling_num":    1,
		"name_cache":       "Distribution restyling",
		"is_active":        true,
	}, http.StatusCreated)
	variantID := IntFromJSON(t, variant, "id")
	variantBodyID := createVehicleGroupBodyForVariant(
		t,
		c,
		variantID,
		"glass_distribution_variant_body",
	)

	// Use prefix-only Eurocodes in the distribution workflow fixture. This test
	// verifies matching, hierarchy normalization, persistence, and unbinding; it
	// must not accidentally select parser-owned glass options that require
	// parameter values. Required-option validation has a dedicated test below.
	windshieldKindID := createProductKind(t, c, "GLASS_DISTRIBUTION_WINDSHIELD")
	rearKindID := createProductKind(t, c, "GLASS_DISTRIBUTION_REAR")
	firstProductID := createProductWithEurocodeAndKind(
		t,
		c,
		"GLASS_DISTRIBUTION_FIRST",
		eurocodePrefix,
		windshieldKindID,
	)
	secondProductID := createProductWithEurocodeAndKind(
		t,
		c,
		"GLASS_DISTRIBUTION_SECOND",
		eurocodePrefix,
		rearKindID,
	)
	thirdProductID := createProductWithEurocodeAndKind(
		t,
		c,
		"GLASS_DISTRIBUTION_THIRD",
		eurocodePrefix,
		windshieldKindID,
	)
	nonMatchingProductID := createProductWithEurocodeAndKind(
		t,
		c,
		"GLASS_DISTRIBUTION_NON_MATCHING",
		vehicleGroupGlassDifferentEurocodePrefix(eurocodePrefix),
		windshieldKindID,
	)

	t.Cleanup(func() {
		deleteVehicleGroupProductBindings(t, c, group.ID)
	})

	context := c.DoJSON(
		t,
		http.MethodGet,
		fmt.Sprintf("/api/vehicle-groups/%d/glasses/context", group.ID),
		nil,
		http.StatusOK,
	)
	if context["eurocode"] != eurocodePrefix {
		t.Fatalf("expected context Eurocode %s, got %v", eurocodePrefix, context["eurocode"])
	}
	assertVehicleGroupGlassVariantArticleNum(t, context, variantID, variantArticleNum)

	candidatePath := fmt.Sprintf("/api/vehicle-groups/%d/glasses/products", group.ID)
	candidates := c.DoJSON(t, http.MethodGet, candidatePath, nil, http.StatusOK)
	assertCollectionContainsID(t, candidates, firstProductID, true)
	assertCollectionContainsID(t, candidates, secondProductID, true)
	assertCollectionContainsID(t, candidates, thirdProductID, true)
	assertCollectionContainsID(t, candidates, nonMatchingProductID, false)
	assertCollectionRowBool(t, candidates, firstProductID, "has_missing_required_parameters", false)
	assertCollectionRowBool(t, candidates, secondProductID, "has_missing_required_parameters", false)
	assertCollectionRowBool(t, candidates, thirdProductID, "has_missing_required_parameters", false)

	filteredPath := candidatePath + "?params=" + url.QueryEscape(mustCollectionParamsJSON(t, map[string]any{
		"from":  0,
		"count": 100,
		"filter": []any{
			map[string]any{
				"f": map[string]any{
					"product_kind_id": map[string]any{
						"o": "e",
						"v": windshieldKindID,
					},
				},
			},
		},
	}))
	filtered := c.DoJSON(t, http.MethodGet, filteredPath, nil, http.StatusOK)
	assertCollectionContainsID(t, filtered, firstProductID, true)
	assertCollectionContainsID(t, filtered, secondProductID, false)
	assertCollectionContainsID(t, filtered, thirdProductID, true)

	searchPath := candidatePath + "?params=" + url.QueryEscape(mustCollectionParamsJSON(t, map[string]any{
		"from":  0,
		"count": 100,
		"filter": []any{
			map[string]any{
				"f": map[string]any{
					"search_column": map[string]any{
						"o": "ilk",
						"v": "%GLASS_DISTRIBUTION_SECOND%",
					},
				},
			},
		},
	}))
	searched := c.DoJSON(t, http.MethodGet, searchPath, nil, http.StatusOK)
	assertCollectionContainsID(t, searched, firstProductID, false)
	assertCollectionContainsID(t, searched, secondProductID, true)
	assertCollectionContainsID(t, searched, thirdProductID, false)

	firstDistribution := c.DoJSON(
		t,
		http.MethodPost,
		fmt.Sprintf("/api/vehicle-groups/%d/glasses/distribute", group.ID),
		map[string]any{
			"product_ids":               []int{firstProductID, thirdProductID},
			"whole_group_selected":      false,
			"vehicle_group_variant_ids": []int{group.BaseVariantID},
			"vehicle_group_body_ids":    []int{},
		},
		http.StatusCreated,
	)
	firstDistributionID := IntFromJSON(t, firstDistribution, "distribution_id")
	if IntFromJSON(t, firstDistribution, "bound_product_count") != 2 {
		t.Fatalf("expected two bound products, got %#v", firstDistribution)
	}
	assertJSONIntArrayContains(t, firstDistribution, "bound_product_ids", firstProductID)
	assertJSONIntArrayContains(t, firstDistribution, "bound_product_ids", thirdProductID)
	assertJSONIntArrayContains(t, firstDistribution, "vehicle_group_variant_ids", group.BaseVariantID)
	assertJSONIntArrayContains(t, firstDistribution, "vehicle_group_body_ids", baseBodyID)
	assertJSONIntArrayAbsent(t, firstDistribution, "vehicle_group_body_ids", variantBodyID)

	remaining := c.DoJSON(t, http.MethodGet, candidatePath, nil, http.StatusOK)
	assertCollectionContainsID(t, remaining, firstProductID, false)
	assertCollectionContainsID(t, remaining, secondProductID, true)
	assertCollectionContainsID(t, remaining, thirdProductID, false)

	detail := c.DoJSON(
		t,
		http.MethodGet,
		fmt.Sprintf("/api/vehicle-group-product-distributions/%d", firstDistributionID),
		nil,
		http.StatusOK,
	)
	assertJSONIntArrayContains(t, detail, "product_ids", firstProductID)
	assertJSONIntArrayContains(t, detail, "product_ids", thirdProductID)
	assertJSONIntArrayContains(t, detail, "vehicle_group_variant_ids", group.BaseVariantID)
	assertJSONIntArrayContains(t, detail, "vehicle_group_body_ids", baseBodyID)

	c.DoJSON(
		t,
		http.MethodPost,
		fmt.Sprintf("/api/vehicle-groups/%d/glasses/distribute", group.ID),
		map[string]any{
			"product_ids":               []int{firstProductID},
			"whole_group_selected":      true,
			"vehicle_group_variant_ids": []int{},
			"vehicle_group_body_ids":    []int{},
		},
		http.StatusBadRequest,
	)

	secondDistribution := c.DoJSON(
		t,
		http.MethodPost,
		fmt.Sprintf("/api/vehicle-groups/%d/glasses/distribute", group.ID),
		map[string]any{
			"product_ids":               []int{secondProductID},
			"whole_group_selected":      true,
			"vehicle_group_variant_ids": []int{},
			"vehicle_group_body_ids":    []int{},
		},
		http.StatusCreated,
	)
	if secondDistribution["whole_group_selected"] != true {
		t.Fatalf("expected whole_group_selected=true, got %#v", secondDistribution)
	}
	assertJSONIntArrayContains(t, secondDistribution, "vehicle_group_variant_ids", group.BaseVariantID)
	assertJSONIntArrayContains(t, secondDistribution, "vehicle_group_variant_ids", variantID)
	assertJSONIntArrayContains(t, secondDistribution, "vehicle_group_body_ids", baseBodyID)
	assertJSONIntArrayContains(t, secondDistribution, "vehicle_group_body_ids", variantBodyID)

	noneRemaining := c.DoJSON(t, http.MethodGet, candidatePath, nil, http.StatusOK)
	assertCollectionContainsID(t, noneRemaining, firstProductID, false)
	assertCollectionContainsID(t, noneRemaining, secondProductID, false)
	assertCollectionContainsID(t, noneRemaining, thirdProductID, false)
}

func TestVehicleGroupGlassDistributionRejectsForeignBody(t *testing.T) {
	c := NewClient(t)
	c.Login(t)

	eurocodePrefix := vehicleGroupGlassTestEurocodePrefix(t)

	group := createVehicleGroupWithBase(t, c, "glass_distribution_validation_group")
	c.DoJSON(t, http.MethodPatch, fmt.Sprintf("/api/vehicle-groups/%d", group.ID), map[string]any{
		"eurocode": eurocodePrefix,
	}, http.StatusOK)
	otherGroup := createVehicleGroupWithBase(t, c, "glass_distribution_other_group")
	foreignBodyID := createVehicleGroupBodyForVariant(
		t,
		c,
		otherGroup.BaseVariantID,
		"glass_distribution_foreign_body",
	)
	kindID := createProductKind(t, c, "GLASS_DISTRIBUTION_VALIDATION_KIND")
	productID := createProductWithEurocodeAndKind(
		t,
		c,
		"GLASS_DISTRIBUTION_VALIDATION_PRODUCT",
		eurocodePrefix,
		kindID,
	)

	c.DoJSON(
		t,
		http.MethodPost,
		fmt.Sprintf("/api/vehicle-groups/%d/glasses/distribute", group.ID),
		map[string]any{
			"product_ids":               []int{productID},
			"whole_group_selected":      false,
			"vehicle_group_variant_ids": []int{},
			"vehicle_group_body_ids":    []int{foreignBodyID},
		},
		http.StatusBadRequest,
	)
}

func assertVehicleGroupGlassVariantArticleNum(
	t *testing.T,
	context map[string]any,
	variantID int,
	want string,
) {
	t.Helper()

	variants, ok := context["variants"].([]any)
	if !ok {
		t.Fatalf("expected context variants array, got %T", context["variants"])
	}

	for _, rawVariant := range variants {
		variant, ok := rawVariant.(map[string]any)
		if !ok {
			t.Fatalf("expected variant object, got %T", rawVariant)
		}
		if IntFromJSON(t, variant, "id") != variantID {
			continue
		}
		if got := StringFromJSON(t, variant, "article_num"); got != want {
			t.Fatalf("unexpected variant article_num: got %q, want %q", got, want)
		}
		return
	}

	t.Fatalf("variant %d not found in glass context", variantID)
}

func createVehicleGroupBodyForVariant(
	t *testing.T,
	c *Client,
	variantID int,
	prefix string,
) int {
	t.Helper()

	created := c.DoJSON(t, http.MethodPost, "/api/vehicle-group-bodies", map[string]any{
		"vehicle_group_variant_id": variantID,
		"body_type_code":           nil,
		"series_codes":             []string{TestID(prefix + "_series")},
		"index_codes":              []string{TestID(prefix + "_index")},
		"year_from":                2020,
		"year_to":                  2025,
		"name":                     TestID(prefix + "_name"),
		"descr_cache":              TestID(prefix + "_descr"),
		"is_active":                true,
	}, http.StatusCreated)
	return IntFromJSON(t, created, "id")
}

func vehicleGroupGlassTestEurocodePrefix(t *testing.T) string {
	t.Helper()

	hasher := fnv.New32a()
	_, _ = hasher.Write([]byte(TestID(t.Name())))
	value := hasher.Sum32()
	const alphabet = "0123456789ABCDEFGHIJKLMNOPQRSTUVWXYZ"
	result := [4]byte{}
	for index := len(result) - 1; index >= 0; index-- {
		result[index] = alphabet[value%uint32(len(alphabet))]
		value /= uint32(len(alphabet))
	}
	return string(result[:])
}

func vehicleGroupGlassDifferentEurocodePrefix(prefix string) string {
	if len(prefix) != 4 {
		return "ZZZZ"
	}
	first := byte('Z')
	if prefix[0] == first {
		first = 'Y'
	}
	return string([]byte{first, prefix[1], prefix[2], prefix[3]})
}

func createProductWithEurocodeAndKind(
	t *testing.T,
	c *Client,
	prefix string,
	eurocode string,
	productKindID int,
) int {
	t.Helper()

	refs := createProductTestReferences(t, c, prefix, productKindID)
	created := c.DoJSON(t, http.MethodPost, "/api/products", map[string]any{
		"product_source":      testProductSource,
		"product_source_code": TestID(prefix + "_SOURCE_CODE"),
		"eurocode":            eurocode,
		"article_num":         TestID(prefix + "_ARTICLE"),
		"product_brand_id":    refs.ProductBrandID,
		"product_class":       productTestClassList(refs),
		"supplier_id":         refs.SupplierID,
		// Distribution workflow fixtures start without selected glass options.
		// Required-option behavior is configured explicitly by the dedicated test.
		"features":                      []map[string]any{},
		"description":                   TestID(prefix),
		"product_kind_id":               refs.ProductKindID,
		"glass_manufacturing_type_code": refs.GlassManufacturingTypeCode,
		"glass_mount_type_code":         refs.GlassMountTypeCode,
		"glass_color_code":              refs.GlassColorCode,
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

func mustCollectionParamsJSON(t *testing.T, value any) string {
	t.Helper()
	data, err := json.Marshal(value)
	if err != nil {
		t.Fatalf("marshal collection params: %v", err)
	}
	return string(data)
}

func assertCollectionContainsID(
	t *testing.T,
	collection map[string]any,
	id int,
	want bool,
) {
	t.Helper()
	rows, ok := collection["rows"].([]any)
	if !ok {
		t.Fatalf("expected collection rows, got %T", collection["rows"])
	}
	found := false
	for _, rawRow := range rows {
		row, ok := rawRow.(map[string]any)
		if !ok {
			continue
		}
		if IntFromJSON(t, row, "id") == id {
			found = true
			break
		}
	}
	if found != want {
		t.Fatalf("collection membership for id %d: got %t, want %t", id, found, want)
	}
}

func assertJSONIntArrayContains(t *testing.T, body map[string]any, field string, id int) {
	t.Helper()
	values, ok := body[field].([]any)
	if !ok {
		t.Fatalf("expected %s array, got %T", field, body[field])
	}
	for _, value := range values {
		if intValue, ok := value.(float64); ok && int(intValue) == id {
			return
		}
	}
	t.Fatalf("expected %s to contain %d, got %#v", field, id, values)
}

func assertJSONIntArrayAbsent(t *testing.T, body map[string]any, field string, id int) {
	t.Helper()
	values, ok := body[field].([]any)
	if !ok {
		t.Fatalf("expected %s array, got %T", field, body[field])
	}
	for _, value := range values {
		if intValue, ok := value.(float64); ok && int(intValue) == id {
			t.Fatalf("expected %s not to contain %d, got %#v", field, id, values)
		}
	}
}

func TestVehicleGroupGlassUnbindReturnsProductToCandidateSelection(t *testing.T) {
	c := NewClient(t)
	c.Login(t)

	eurocodePrefix := vehicleGroupGlassTestEurocodePrefix(t)

	group := createVehicleGroupWithBase(t, c, "glass_distribution_unbind_group")
	c.DoJSON(t, http.MethodPatch, fmt.Sprintf("/api/vehicle-groups/%d", group.ID), map[string]any{
		"eurocode": eurocodePrefix,
	}, http.StatusOK)
	productKindID := createProductKind(t, c, "GLASS_DISTRIBUTION_UNBIND_KIND")
	productID := createProductWithEurocodeAndKind(
		t,
		c,
		"GLASS_DISTRIBUTION_UNBIND_PRODUCT",
		eurocodePrefix,
		productKindID,
	)
	t.Cleanup(func() {
		deleteVehicleGroupProductBindings(t, c, group.ID)
	})

	distribution := c.DoJSON(
		t,
		http.MethodPost,
		fmt.Sprintf("/api/vehicle-groups/%d/glasses/distribute", group.ID),
		map[string]any{
			"product_ids":               []int{productID},
			"whole_group_selected":      true,
			"vehicle_group_variant_ids": []int{},
			"vehicle_group_body_ids":    []int{},
		},
		http.StatusCreated,
	)
	distributionID := IntFromJSON(t, distribution, "distribution_id")

	bindingParams := mustCollectionParamsJSON(t, map[string]any{
		"from":  0,
		"count": 10,
		"filter": []any{
			map[string]any{
				"f": map[string]any{
					"vehicle_group_id": map[string]any{
						"o": "e",
						"v": group.ID,
					},
					"product_id": map[string]any{
						"o": "e",
						"v": productID,
					},
				},
			},
		},
	})
	bindings := c.DoJSON(
		t,
		http.MethodGet,
		"/api/product-vehicle-groups?params="+url.QueryEscape(bindingParams),
		nil,
		http.StatusOK,
	)
	rows, ok := bindings["rows"].([]any)
	if !ok || len(rows) != 1 {
		t.Fatalf("expected one product binding, got %#v", bindings["rows"])
	}
	binding, ok := rows[0].(map[string]any)
	if !ok {
		t.Fatalf("expected product binding object, got %T", rows[0])
	}
	bindingID := IntFromJSON(t, binding, "id")

	c.DoJSON(
		t,
		http.MethodDelete,
		fmt.Sprintf("/api/product-vehicle-groups/%d", bindingID),
		nil,
		http.StatusOK,
	)

	candidates := c.DoJSON(
		t,
		http.MethodGet,
		fmt.Sprintf("/api/vehicle-groups/%d/glasses/products", group.ID),
		nil,
		http.StatusOK,
	)
	assertCollectionContainsID(t, candidates, productID, true)

	c.DoJSON(
		t,
		http.MethodGet,
		fmt.Sprintf("/api/vehicle-group-product-distributions/%d", distributionID),
		nil,
		http.StatusNotFound,
	)
}

func deleteVehicleGroupProductBindings(t *testing.T, c *Client, vehicleGroupID int) {
	t.Helper()

	params := mustCollectionParamsJSON(t, map[string]any{
		"from":  0,
		"count": 100,
		"filter": []any{
			map[string]any{
				"f": map[string]any{
					"vehicle_group_id": map[string]any{
						"o": "e",
						"v": vehicleGroupID,
					},
				},
			},
		},
	})
	bindings := c.DoJSON(
		t,
		http.MethodGet,
		"/api/product-vehicle-groups?params="+url.QueryEscape(params),
		nil,
		http.StatusOK,
	)
	rows, ok := bindings["rows"].([]any)
	if !ok {
		t.Fatalf("expected product binding rows during cleanup, got %T", bindings["rows"])
	}
	for _, rawRow := range rows {
		row, ok := rawRow.(map[string]any)
		if !ok {
			continue
		}
		bindingID := IntFromJSON(t, row, "id")
		c.DoJSON(
			t,
			http.MethodDelete,
			fmt.Sprintf("/api/product-vehicle-groups/%d", bindingID),
			nil,
			http.StatusOK,
		)
	}
}

func TestVehicleGroupGlassDistributionRequiresOptionParameterValues(t *testing.T) {
	c := NewClient(t)
	c.Login(t)

	eurocodePrefix := vehicleGroupGlassTestEurocodePrefix(t)

	group := createVehicleGroupWithBase(t, c, "glass_distribution_required_parameters_group")
	c.DoJSON(t, http.MethodPatch, fmt.Sprintf("/api/vehicle-groups/%d", group.ID), map[string]any{
		"eurocode": eurocodePrefix,
	}, http.StatusOK)
	productKindID := createProductKind(t, c, "GLASS_DISTRIBUTION_REQUIRED_PARAMETERS_KIND")
	productID := createProductWithEurocodeAndKind(
		t,
		c,
		"GLASS_DISTRIBUTION_REQUIRED_PARAMETERS_PRODUCT",
		eurocodePrefix,
		productKindID,
	)
	t.Cleanup(func() {
		deleteVehicleGroupProductBindings(t, c, group.ID)
	})

	c.DoJSON(t, http.MethodPatch, fmt.Sprintf("/api/products/%d", productID), map[string]any{
		"features": []map[string]any{
			{
				"glass_feature_code":    "humidity_sensor",
				"value":                 true,
				"eurocode_option_codes": []string{"O"},
			},
		},
	}, http.StatusOK)

	candidatePath := fmt.Sprintf("/api/vehicle-groups/%d/glasses/products", group.ID)
	candidates := c.DoJSON(t, http.MethodGet, candidatePath, nil, http.StatusOK)
	assertCollectionRowBool(t, candidates, productID, "has_missing_required_parameters", true)

	distributePath := fmt.Sprintf("/api/vehicle-groups/%d/glasses/distribute", group.ID)
	distributionInput := map[string]any{
		"product_ids":               []int{productID},
		"whole_group_selected":      true,
		"vehicle_group_variant_ids": []int{},
		"vehicle_group_body_ids":    []int{},
	}
	c.DoJSON(t, http.MethodPost, distributePath, distributionInput, http.StatusBadRequest)

	updatedParameters := c.DoJSONArray(
		t,
		http.MethodPatch,
		fmt.Sprintf("/api/products/%d/feature-parameters/silkscreen_window_mount", productID),
		map[string]any{
			"catalogue_value_codes": []string{"sensor"},
			"integer_value":         nil,
			"boolean_value":         nil,
			"text_value":            nil,
			"is_removed":            false,
		},
		http.StatusOK,
	)
	updatedMountParameter := assertProductParameterPresent(
		t,
		updatedParameters,
		"silkscreen_window_mount",
	)
	assertStringArrayValue(
		t,
		updatedMountParameter,
		"selected_catalogue_value_codes",
		[]string{"sensor"},
	)

	candidates = c.DoJSON(t, http.MethodGet, candidatePath, nil, http.StatusOK)
	assertCollectionRowBool(t, candidates, productID, "has_missing_required_parameters", false)

	distribution := c.DoJSON(t, http.MethodPost, distributePath, distributionInput, http.StatusCreated)
	if IntFromJSON(t, distribution, "bound_product_count") != 1 {
		t.Fatalf("expected one bound product, got %#v", distribution)
	}
}

func assertCollectionRowBool(
	t *testing.T,
	collection map[string]any,
	id int,
	field string,
	want bool,
) {
	t.Helper()

	rows, ok := collection["rows"].([]any)
	if !ok {
		t.Fatalf("expected collection rows, got %T", collection["rows"])
	}
	for _, rawRow := range rows {
		row, ok := rawRow.(map[string]any)
		if !ok || IntFromJSON(t, row, "id") != id {
			continue
		}
		got, ok := row[field].(bool)
		if !ok {
			t.Fatalf("expected %s to be bool for row %d, got %T", field, id, row[field])
		}
		if got != want {
			t.Fatalf("unexpected %s for row %d: got %t, want %t", field, id, got, want)
		}
		return
	}

	t.Fatalf("row %d not found", id)
}
