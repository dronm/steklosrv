//go:build integration

package apitest

import (
	"encoding/json"
	"fmt"
	"net/http"
	"net/url"
	"os"
	"strings"
	"testing"
)

func TestPopularityTypeCRUD(t *testing.T) {
	c := NewClient(t)
	c.Login(t)

	RunGeneratedKeyCRUD(t, c, GeneratedKeyCRUDCase{
		Name:     "popularity type",
		BasePath: "/api/popularity-types",
		CreateBody: map[string]any{
			"code":       os.Getpid(),
			"name":       TestID("popularity_type"),
			"item_count": 1,
		},
		UpdateBody: map[string]any{
			"name": "Updated popularity type",
		},
		KeyFromBody: IDKey,
		CheckUpdated: func(t *testing.T, detail map[string]any) {
			t.Helper()

			if detail["name"] != "Updated popularity type" {
				t.Fatalf("expected updated popularity type name, got %v", detail["name"])
			}
		},
	})
}

func TestVehicleTypeCRUD(t *testing.T) {
	c := NewClient(t)
	c.Login(t)

	RunGeneratedKeyCRUD(t, c, GeneratedKeyCRUDCase{
		Name:     "vehicle type",
		BasePath: "/api/vehicle-types",
		CreateBody: map[string]any{
			"name": TestID("vehicle_type"),
			"code": os.Getpid(),
		},
		UpdateBody: map[string]any{
			"name": TestID("vehicle_type_updated"),
		},
		KeyFromBody: IDKey,
	})
}

func TestVehicleBrandCRUD(t *testing.T) {
	c := NewClient(t)
	c.Login(t)

	countryID := createCountry(t, c, "vehicle_brand_country")

	RunGeneratedKeyCRUD(t, c, GeneratedKeyCRUDCase{
		Name:     "vehicle brand",
		BasePath: "/api/vehicle-brands",
		CreateBody: map[string]any{
			"name":          TestID("vehicle_brand"),
			"name_rus":      "Тестовая марка",
			"default_name":  "rus",
			"name_variants": "Тестовая марка, Марка",
			"country_id":    countryID,
			"is_active":     true,
		},
		UpdateBody: map[string]any{
			"name_rus":      "Обновленная марка",
			"name_variants": "Обновленная марка, Марка",
		},
		KeyFromBody: IDKey,
		CheckCreated: func(t *testing.T, detail map[string]any) {
			t.Helper()

			if IntFromJSON(t, detail, "country_id") != countryID {
				t.Fatalf("expected country_id %d, got %v", countryID, detail["country_id"])
			}
		},
		CheckUpdated: func(t *testing.T, detail map[string]any) {
			t.Helper()

			if detail["name_rus"] != "Обновленная марка" {
				t.Fatalf("expected updated name_rus, got %v", detail["name_rus"])
			}

			if detail["name_variants"] != "Обновленная марка, Марка" {
				t.Fatalf("expected updated name_variants, got %v", detail["name_variants"])
			}
		},
	})
}

func TestVehicleModelCRUD(t *testing.T) {
	c := NewClient(t)
	c.Login(t)

	brandID := createVehicleBrand(t, c, "vehicle_model_brand")
	vehicleTypeID := createVehicleType(t, c, "vehicle_model_type")

	RunGeneratedKeyCRUD(t, c, GeneratedKeyCRUDCase{
		Name:     "vehicle model",
		BasePath: "/api/vehicle-models",
		CreateBody: map[string]any{
			"vehicle_brand_id": brandID,
			"name":             TestID("vehicle_model"),
			"name_rus":         "Тестовая модель",
			"default_name":     "rus",
			"name_variants":    "Тестовая модель, Модель",
			"vehicle_type_id":  vehicleTypeID,
			"is_active":        true,
		},
		UpdateBody: map[string]any{
			"name_rus":      "Обновленная модель",
			"name_variants": "Обновленная модель, Модель",
		},
		KeyFromBody: IDKey,
		CheckUpdated: func(t *testing.T, detail map[string]any) {
			t.Helper()

			if detail["name_rus"] != "Обновленная модель" {
				t.Fatalf("expected updated name_rus, got %v", detail["name_rus"])
			}
		},
	})
}

func TestVehicleBodyTypeCRUD(t *testing.T) {
	c := NewClient(t)
	c.Login(t)

	code := TestID("vehicle_body_type")
	RunGeneratedKeyCRUD(t, c, GeneratedKeyCRUDCase{
		Name:     "vehicle body type",
		BasePath: "/api/vehicle-body-types",
		CreateBody: map[string]any{
			"code":      code,
			"name":      "Test vehicle body type",
			"is_active": true,
		},
		UpdateBody: map[string]any{
			"name": "Updated vehicle body type",
		},
		KeyFromBody: IDKey,
		CheckCreated: func(t *testing.T, detail map[string]any) {
			t.Helper()

			if detail["code"] != code {
				t.Fatalf("expected vehicle body type code %q, got %v", code, detail["code"])
			}
		},
		CheckUpdated: func(t *testing.T, detail map[string]any) {
			t.Helper()

			if detail["name"] != "Updated vehicle body type" {
				t.Fatalf("expected updated vehicle body type name, got %v", detail["name"])
			}
		},
	})
}

func TestVehicleRegionCRUD(t *testing.T) {
	c := NewClient(t)
	c.Login(t)

	code := TestID("vehicle_region")
	RunGeneratedKeyCRUD(t, c, GeneratedKeyCRUDCase{
		Name:     "vehicle region",
		BasePath: "/api/vehicle-regions",
		CreateBody: map[string]any{
			"code":        code,
			"name":        "Test vehicle region",
			"description": "Test region description",
		},
		UpdateBody: map[string]any{
			"name":        "Updated vehicle region",
			"description": "Updated region description",
		},
		KeyFromBody: IDKey,
		CheckCreated: func(t *testing.T, detail map[string]any) {
			t.Helper()

			if detail["code"] != code {
				t.Fatalf("expected vehicle region code %q, got %v", code, detail["code"])
			}
		},
		CheckUpdated: func(t *testing.T, detail map[string]any) {
			t.Helper()

			if detail["name"] != "Updated vehicle region" {
				t.Fatalf("expected updated vehicle region name, got %v", detail["name"])
			}
			if detail["description"] != "Updated region description" {
				t.Fatalf("expected updated vehicle region description, got %v", detail["description"])
			}
		},
	})
}

func TestVehicleBodyNameCRUD(t *testing.T) {
	c := NewClient(t)
	c.Login(t)

	RunGeneratedKeyCRUD(t, c, GeneratedKeyCRUDCase{
		Name:     "vehicle body name",
		BasePath: "/api/vehicle-body-names",
		CreateBody: map[string]any{
			"name": TestID("vehicle_body_name"),
		},
		UpdateBody: map[string]any{
			"name": TestID("vehicle_body_name_updated"),
		},
		KeyFromBody: IDKey,
	})
}

func TestVehicleGroupCRUD(t *testing.T) {
	c := NewClient(t)
	c.Login(t)

	modelID := createVehicleModel(t, c, "vehicle_group_model")
	regionCode := createVehicleRegionCatalogueItem(t, c, "vehicle_group_region")
	articleNum := TestID("vehicle_group_article")

	created := c.DoJSON(t, http.MethodPost, "/api/vehicle-groups", map[string]any{
		"vehicle_model_id":          modelID,
		"generation_num":            8,
		"generation_code":           "XV70",
		"generation_num_descr_type": "arab",
		"generation_descr_type":     "code",
		"eurocode":                  "8428",
		"article_num":               articleNum,
		"name_cache":                "Toyota Camry VIII XV70",
		"is_active":                 true,
		"base_variant": map[string]any{
			"article_num":   articleNum + "-WDR0",
			"year_from":     2017,
			"year_to":       2024,
			"region_code":   regionCode,
			"restyling_num": 0,
			"name_cache":    "Toyota Camry 2017-2024 XV70 World",
			"is_active":     true,
		},
	}, http.StatusCreated)

	id := IntFromJSON(t, created, "id")
	baseVariantID := IntFromJSON(t, created, "base_variant_id")
	detailPath := fmt.Sprintf("/api/vehicle-groups/%d", id)
	t.Cleanup(func() {
		c.DeleteIgnore(t, detailPath)
	})

	detail := c.DoJSON(t, http.MethodGet, detailPath, nil, http.StatusOK)
	if IntFromJSON(t, detail, "vehicle_model_id") != modelID {
		t.Fatalf("expected vehicle_model_id %d, got %v", modelID, detail["vehicle_model_id"])
	}
	if detail["article_num"] != articleNum {
		t.Fatalf("expected article_num %q, got %v", articleNum, detail["article_num"])
	}

	baseVariant := c.DoJSON(t, http.MethodGet, fmt.Sprintf("/api/vehicle-group-variants/%d", baseVariantID), nil, http.StatusOK)
	if baseVariant["is_base"] != true {
		t.Fatalf("expected base variant is_base=true, got %v", baseVariant["is_base"])
	}
	if baseVariant["region_code"] != regionCode {
		t.Fatalf("expected base variant region_code %q, got %v", regionCode, baseVariant["region_code"])
	}

	c.DoJSON(t, http.MethodGet, "/api/vehicle-groups", nil, http.StatusOK)
	c.DoJSON(t, http.MethodPatch, detailPath, map[string]any{
		"name_cache": "Updated Toyota Camry VIII XV70",
	}, http.StatusOK)

	updated := c.DoJSON(t, http.MethodGet, detailPath, nil, http.StatusOK)
	if updated["name_cache"] != "Updated Toyota Camry VIII XV70" {
		t.Fatalf("expected updated name_cache, got %v", updated["name_cache"])
	}

	c.DoJSON(t, http.MethodDelete, detailPath, nil, http.StatusOK)
	c.DoJSON(t, http.MethodGet, detailPath, nil, http.StatusNotFound)
}

func TestVehicleGroupVariantCRUD(t *testing.T) {
	c := NewClient(t)
	c.Login(t)

	groupID := createVehicleGroup(t, c, "vehicle_group_variant_group")
	regionCode := createVehicleRegionCatalogueItem(t, c, "vehicle_group_variant_region")

	RunGeneratedKeyCRUD(t, c, GeneratedKeyCRUDCase{
		Name:     "vehicle group variant",
		BasePath: "/api/vehicle-group-variants",
		CreateBody: map[string]any{
			"vehicle_group_id": groupID,
			"article_num":      TestID("vehicle_group_variant_article"),
			"is_base":          false,
			"year_from":        2021,
			"year_to":          2024,
			"region_code":      regionCode,
			"restyling_num":    1,
			"name_cache":       "Restyling variant",
			"is_active":        true,
		},
		UpdateBody: map[string]any{
			"name_cache": "Updated restyling variant",
		},
		KeyFromBody: IDKey,
		CheckUpdated: func(t *testing.T, detail map[string]any) {
			t.Helper()

			if detail["name_cache"] != "Updated restyling variant" {
				t.Fatalf("expected updated variant name_cache, got %v", detail["name_cache"])
			}
		},
	})
}

func TestVehicleGroupBodyCRUD(t *testing.T) {
	c := NewClient(t)
	c.Login(t)

	variantID := createVehicleGroupVariant(t, c, "vehicle_group_body_variant")
	bodyTypeCode := createVehicleBodyTypeCatalogueItem(t, c, "vehicle_group_body_type")

	RunGeneratedKeyCRUD(t, c, GeneratedKeyCRUDCase{
		Name:     "vehicle group body",
		BasePath: "/api/vehicle-group-bodies",
		CreateBody: map[string]any{
			"vehicle_group_variant_id": variantID,
			"body_type_code":           nil,
			"series_codes":             []string{"XV70", "XV75"},
			"index_codes":              []string{"ASV70", "AXVH70"},
			"year_from":                2017,
			"year_to":                  2024,
			"name":                     "GR Sport",
			"descr_cache":              "Toyota Camry GR Sport 4D Sedan",
			"is_active":                true,
		},
		UpdateBody: map[string]any{
			"body_type_code": bodyTypeCode,
			"descr_cache":    "Updated Toyota Camry GR Sport 4D Sedan",
		},
		KeyFromBody: IDKey,
		CheckCreated: func(t *testing.T, detail map[string]any) {
			t.Helper()

			if detail["body_type_code"] != nil {
				t.Fatalf("expected nullable body_type_code, got %v", detail["body_type_code"])
			}
		},
		CheckUpdated: func(t *testing.T, detail map[string]any) {
			t.Helper()

			if detail["body_type_code"] != bodyTypeCode {
				t.Fatalf("expected body_type_code %q, got %v", bodyTypeCode, detail["body_type_code"])
			}
			if detail["descr_cache"] != "Updated Toyota Camry GR Sport 4D Sedan" {
				t.Fatalf("expected updated body descr_cache, got %v", detail["descr_cache"])
			}
		},
	})
}

func TestVehicleGroupVariantMerge(t *testing.T) {
	c := NewClient(t)
	c.Login(t)

	left := createVehicleGroupWithBase(t, c, "vehicle_merge_left")
	right := createVehicleGroupWithBase(t, c, "vehicle_merge_right")
	bodyTypeCode := createVehicleBodyTypeCatalogueItem(t, c, "vehicle_merge_body_type")

	leftBody := c.DoJSON(t, http.MethodPost, "/api/vehicle-group-bodies", map[string]any{
		"vehicle_group_variant_id": left.BaseVariantID,
		"body_type_code":           bodyTypeCode,
		"series_codes":             []string{"XV70"},
		"index_codes":              []string{"CAMRY70"},
		"year_from":                2021,
		"year_to":                  2024,
		"name":                     "Sedan",
		"descr_cache":              "Toyota Camry 2021-24",
		"is_active":                true,
	}, http.StatusCreated)
	leftBodyID := IntFromJSON(t, leftBody, "id")

	rightBody := c.DoJSON(t, http.MethodPost, "/api/vehicle-group-bodies", map[string]any{
		"vehicle_group_variant_id": right.BaseVariantID,
		"body_type_code":           bodyTypeCode,
		"series_codes":             []string{"XV70"},
		"index_codes":              []string{"DALSV70"},
		"year_from":                2021,
		"year_to":                  2023,
		"name":                     "Sedan",
		"descr_cache":              "Daihatsu Altis 2021-23",
		"is_active":                true,
	}, http.StatusCreated)
	rightBodyID := IntFromJSON(t, rightBody, "id")

	c.DoJSON(t, http.MethodPost, "/api/vehicle-group-variants/merge", map[string]any{
		"target_article_num": left.BaseVariantArticleNum,
		"other_article_num":  right.BaseVariantArticleNum,
	}, http.StatusOK)

	// Merging the same pair in the opposite order must stay idempotent.
	c.DoJSON(t, http.MethodPost, "/api/vehicle-group-variants/merge", map[string]any{
		"target_article_num": right.BaseVariantArticleNum,
		"other_article_num":  left.BaseVariantArticleNum,
	}, http.StatusOK)

	variantIDA := min(left.BaseVariantID, right.BaseVariantID)
	variantIDB := max(left.BaseVariantID, right.BaseVariantID)
	twin := c.DoJSON(
		t,
		http.MethodGet,
		fmt.Sprintf("/api/vehicle-group-variant-twins/%d/%d", variantIDA, variantIDB),
		nil,
		http.StatusOK,
	)
	if IntFromJSON(t, twin, "variant_id_a") != variantIDA || IntFromJSON(t, twin, "variant_id_b") != variantIDB {
		t.Fatalf("expected twin relation between %d and %d, got %#v", variantIDA, variantIDB, twin)
	}

	leftEffectiveBodies := c.DoJSON(
		t,
		http.MethodGet,
		effectiveVehicleGroupBodiesPath(t, left.BaseVariantID),
		nil,
		http.StatusOK,
	)
	assertEffectiveVehicleGroupBody(
		t,
		leftEffectiveBodies,
		leftBodyID,
		left.BaseVariantID,
		left.BaseVariantID,
		left.BaseVariantArticleNum,
		"Toyota Camry 2021-24",
		false,
	)
	assertEffectiveVehicleGroupBody(
		t,
		leftEffectiveBodies,
		rightBodyID,
		left.BaseVariantID,
		right.BaseVariantID,
		right.BaseVariantArticleNum,
		"Daihatsu Altis 2021-23",
		true,
	)

	rightEffectiveBodies := c.DoJSON(
		t,
		http.MethodGet,
		effectiveVehicleGroupBodiesPath(t, right.BaseVariantID),
		nil,
		http.StatusOK,
	)
	assertEffectiveVehicleGroupBody(
		t,
		rightEffectiveBodies,
		rightBodyID,
		right.BaseVariantID,
		right.BaseVariantID,
		right.BaseVariantArticleNum,
		"Daihatsu Altis 2021-23",
		false,
	)
	assertEffectiveVehicleGroupBody(
		t,
		rightEffectiveBodies,
		leftBodyID,
		right.BaseVariantID,
		left.BaseVariantID,
		left.BaseVariantArticleNum,
		"Toyota Camry 2021-24",
		true,
	)

	leftAnalogues := c.DoJSONArray(
		t,
		http.MethodGet,
		fmt.Sprintf("/api/vehicle-groups/%d/bodies/analogues", left.ID),
		nil,
		http.StatusOK,
	)
	leftAnalogue := findVehicleGroupBodyAnalogue(t, leftAnalogues, left.BaseVariantID)
	leftAnalogueText := StringFromJSON(t, leftAnalogue, "analogue")
	for _, expected := range []string{
		TestID("vehicle_merge_left_model_brand"),
		TestID("vehicle_merge_right_model_brand"),
	} {
		if !strings.Contains(leftAnalogueText, expected) {
			t.Fatalf("expected analogue text %q to contain %q", leftAnalogueText, expected)
		}
	}
	if vehicles := StringSliceFromJSON(t, leftAnalogue, "vehicles"); len(vehicles) != 2 {
		t.Fatalf("expected two expanded analogue vehicles, got %#v", vehicles)
	}

	// Unlinking from either direction must remove the symmetric twin relation
	// and both sets of referenced bodies without deleting native bodies.
	c.DoJSON(
		t,
		http.MethodDelete,
		fmt.Sprintf("/api/vehicle-group-variant-twins/%d/%d", variantIDB, variantIDA),
		nil,
		http.StatusOK,
	)

	leftEffectiveBodies = c.DoJSON(
		t,
		http.MethodGet,
		effectiveVehicleGroupBodiesPath(t, left.BaseVariantID),
		nil,
		http.StatusOK,
	)
	assertEffectiveVehicleGroupBody(
		t,
		leftEffectiveBodies,
		leftBodyID,
		left.BaseVariantID,
		left.BaseVariantID,
		left.BaseVariantArticleNum,
		"Toyota Camry 2021-24",
		false,
	)
	assertEffectiveVehicleGroupBodyAbsent(t, leftEffectiveBodies, rightBodyID)

	rightEffectiveBodies = c.DoJSON(
		t,
		http.MethodGet,
		effectiveVehicleGroupBodiesPath(t, right.BaseVariantID),
		nil,
		http.StatusOK,
	)
	assertEffectiveVehicleGroupBody(
		t,
		rightEffectiveBodies,
		rightBodyID,
		right.BaseVariantID,
		right.BaseVariantID,
		right.BaseVariantArticleNum,
		"Daihatsu Altis 2021-23",
		false,
	)
	assertEffectiveVehicleGroupBodyAbsent(t, rightEffectiveBodies, leftBodyID)

	leftAnalogues = c.DoJSONArray(
		t,
		http.MethodGet,
		fmt.Sprintf("/api/vehicle-groups/%d/bodies/analogues", left.ID),
		nil,
		http.StatusOK,
	)
	leftAnalogue = findVehicleGroupBodyAnalogue(t, leftAnalogues, left.BaseVariantID)
	leftAnalogueText = StringFromJSON(t, leftAnalogue, "analogue")
	if !strings.Contains(leftAnalogueText, TestID("vehicle_merge_left_model_brand")) {
		t.Fatalf("expected native analogue text after unlink, got %q", leftAnalogueText)
	}
	if strings.Contains(leftAnalogueText, TestID("vehicle_merge_right_model_brand")) {
		t.Fatalf("expected linked analogue to disappear after unlink, got %q", leftAnalogueText)
	}
	if vehicles := StringSliceFromJSON(t, leftAnalogue, "vehicles"); len(vehicles) != 1 {
		t.Fatalf("expected one expanded analogue vehicle after unlink, got %#v", vehicles)
	}
}

func findVehicleGroupBodyAnalogue(
	t *testing.T,
	rows []any,
	variantID int,
) map[string]any {
	t.Helper()

	for _, rowRaw := range rows {
		row, ok := rowRaw.(map[string]any)
		if !ok {
			t.Fatalf("expected analogue row object, got %T", rowRaw)
		}
		if IntFromJSON(t, row, "vehicle_group_variant_id") == variantID {
			return row
		}
	}

	t.Fatalf("expected analogue row for variant %d, got %#v", variantID, rows)
	return nil
}

func effectiveVehicleGroupBodiesPath(t *testing.T, targetVariantID int) string {
	t.Helper()

	params, err := json.Marshal(map[string]any{
		"from":  0,
		"count": 100,
		"filter": []any{
			map[string]any{
				"f": map[string]any{
					"vehicle_group_variant_id": map[string]any{
						"o": "eq",
						"v": targetVariantID,
					},
				},
			},
		},
	})
	if err != nil {
		t.Fatalf("marshal effective body collection params: %v", err)
	}

	return "/api/vehicle-group-bodies/effective?params=" + url.QueryEscape(string(params))
}

func assertEffectiveVehicleGroupBody(
	t *testing.T,
	collection map[string]any,
	bodyID int,
	targetVariantID int,
	sourceVariantID int,
	sourceArticleNum string,
	expectedDescrCache string,
	isReference bool,
) {
	t.Helper()

	rowsRaw, ok := collection["rows"].([]any)
	if !ok {
		t.Fatalf("expected effective body rows array, got %T", collection["rows"])
	}

	for _, rowRaw := range rowsRaw {
		row, ok := rowRaw.(map[string]any)
		if !ok {
			t.Fatalf("expected effective body row object, got %T", rowRaw)
		}

		if IntFromJSON(t, row, "id") != bodyID {
			continue
		}

		if IntFromJSON(t, row, "vehicle_group_variant_id") != targetVariantID {
			t.Fatalf("body %d: expected target variant %d, got %v", bodyID, targetVariantID, row["vehicle_group_variant_id"])
		}
		if IntFromJSON(t, row, "source_vehicle_group_variant_id") != sourceVariantID {
			t.Fatalf("body %d: expected source variant %d, got %v", bodyID, sourceVariantID, row["source_vehicle_group_variant_id"])
		}
		if row["source_article_num"] != sourceArticleNum {
			t.Fatalf("body %d: expected source article %q, got %v", bodyID, sourceArticleNum, row["source_article_num"])
		}
		if row["descr_cache"] != expectedDescrCache {
			t.Fatalf("body %d: expected descr_cache %q, got %v", bodyID, expectedDescrCache, row["descr_cache"])
		}
		if row["is_reference"] != isReference {
			t.Fatalf("body %d: expected is_reference=%t, got %v", bodyID, isReference, row["is_reference"])
		}

		return
	}

	t.Fatalf("expected effective body %d, got %#v", bodyID, rowsRaw)
}

func assertEffectiveVehicleGroupBodyAbsent(
	t *testing.T,
	collection map[string]any,
	bodyID int,
) {
	t.Helper()

	rowsRaw, ok := collection["rows"].([]any)
	if !ok {
		t.Fatalf("expected effective body rows array, got %T", collection["rows"])
	}

	for _, rowRaw := range rowsRaw {
		row, ok := rowRaw.(map[string]any)
		if !ok {
			t.Fatalf("expected effective body row object, got %T", rowRaw)
		}

		if IntFromJSON(t, row, "id") == bodyID {
			t.Fatalf("expected effective body %d to be absent, got %#v", bodyID, row)
		}
	}
}

type createdVehicleGroup struct {
	ID                    int
	ArticleNum            string
	BaseVariantID         int
	BaseVariantArticleNum string
}

func createVehicleType(t *testing.T, c *Client, prefix string) int {
	t.Helper()

	created := c.DoJSON(t, http.MethodPost, "/api/vehicle-types", map[string]any{
		"name": TestID(prefix),
		"code": os.Getpid(),
	}, http.StatusCreated)
	id := IntFromJSON(t, created, "id")
	t.Cleanup(func() {
		c.DeleteIgnore(t, fmt.Sprintf("/api/vehicle-types/%d", id))
	})

	return id
}

func createVehicleBrand(t *testing.T, c *Client, prefix string) int {
	t.Helper()

	countryID := createCountry(t, c, prefix+"_country")

	created := c.DoJSON(t, http.MethodPost, "/api/vehicle-brands", map[string]any{
		"name":         TestID(prefix),
		"name_rus":     "Тестовая марка",
		"default_name": "rus",
		"country_id":   countryID,
		"is_active":    true,
	}, http.StatusCreated)
	id := IntFromJSON(t, created, "id")
	t.Cleanup(func() {
		c.DeleteIgnore(t, fmt.Sprintf("/api/vehicle-brands/%d", id))
	})

	return id
}

func createVehicleModel(t *testing.T, c *Client, prefix string) int {
	t.Helper()

	brandID := createVehicleBrand(t, c, prefix+"_brand")
	vehicleTypeID := createVehicleType(t, c, prefix+"_type")

	created := c.DoJSON(t, http.MethodPost, "/api/vehicle-models", map[string]any{
		"vehicle_brand_id": brandID,
		"name":             TestID(prefix),
		"name_rus":         "Тестовая модель",
		"default_name":     "rus",
		"name_variants":    "Тестовая модель, Модель",
		"vehicle_type_id":  vehicleTypeID,
		"is_active":        true,
	}, http.StatusCreated)
	id := IntFromJSON(t, created, "id")
	t.Cleanup(func() {
		c.DeleteIgnore(t, fmt.Sprintf("/api/vehicle-models/%d", id))
	})

	return id
}

func createVehicleBodyDoor(t *testing.T, c *Client, prefix string) int {
	t.Helper()

	created := c.DoJSON(t, http.MethodPost, "/api/vehicle-body-doors", map[string]any{
		"name": TestID(prefix),
	}, http.StatusCreated)
	id := IntFromJSON(t, created, "id")
	t.Cleanup(func() {
		c.DeleteIgnore(t, fmt.Sprintf("/api/vehicle-body-doors/%d", id))
	})

	return id
}

func createVehiclePriceCategory(t *testing.T, c *Client) int {
	t.Helper()

	created := c.DoJSON(t, http.MethodPost, "/api/vehicle-price-categories", map[string]any{
		"price_from": float64(os.Getpid() + 3000),
		"price_to":   float64(os.Getpid() + 4000),
	}, http.StatusCreated)
	id := IntFromJSON(t, created, "id")
	t.Cleanup(func() {
		c.DeleteIgnore(t, fmt.Sprintf("/api/vehicle-price-categories/%d", id))
	})

	return id
}

func createVehicleModelGeneration(t *testing.T, c *Client, modelID int) int {
	t.Helper()

	created := c.DoJSON(t, http.MethodPost, "/api/vehicle-model-generations", map[string]any{
		"vehicle_model_id": modelID,
		"generation_num":   TestID("gen_parent"),
		"year_from":        2010,
		"year_to":          2015,
		"is_active":        true,
		"sort_order":       100,
	}, http.StatusCreated)
	id := IntFromJSON(t, created, "id")
	t.Cleanup(func() {
		c.DeleteIgnore(t, fmt.Sprintf("/api/vehicle-model-generations/%d", id))
	})

	return id
}

func createVehicleGroup(t *testing.T, c *Client, prefix string) int {
	t.Helper()

	created := createVehicleGroupWithBase(t, c, prefix)

	return created.ID
}

func createVehicleGroupWithBase(t *testing.T, c *Client, prefix string) createdVehicleGroup {
	t.Helper()

	modelID := createVehicleModel(t, c, prefix+"_model")
	regionCode := createVehicleRegionCatalogueItem(t, c, prefix+"_region")
	articleNum := TestID(prefix + "_article")
	baseArticleNum := articleNum + "_base"

	created := c.DoJSON(t, http.MethodPost, "/api/vehicle-groups", map[string]any{
		"vehicle_model_id":          modelID,
		"generation_num":            10,
		"generation_code":           "E150",
		"generation_num_descr_type": "arab",
		"generation_descr_type":     "code",
		"eurocode":                  TestID(prefix + "_eurocode"),
		"article_num":               articleNum,
		"name_cache":                TestID(prefix + "_name"),
		"is_active":                 true,
		"base_variant": map[string]any{
			"article_num":   baseArticleNum,
			"year_from":     2006,
			"year_to":       2013,
			"region_code":   regionCode,
			"restyling_num": 0,
			"name_cache":    TestID(prefix + "_base"),
			"is_active":     true,
		},
	}, http.StatusCreated)

	id := IntFromJSON(t, created, "id")
	baseVariantID := IntFromJSON(t, created, "base_variant_id")
	t.Cleanup(func() {
		c.DeleteIgnore(t, fmt.Sprintf("/api/vehicle-groups/%d", id))
	})

	return createdVehicleGroup{
		ID:                    id,
		ArticleNum:            articleNum,
		BaseVariantID:         baseVariantID,
		BaseVariantArticleNum: baseArticleNum,
	}
}

func createVehicleGroupVariant(t *testing.T, c *Client, prefix string) int {
	t.Helper()

	groupID := createVehicleGroup(t, c, prefix+"_group")
	regionCode := createVehicleRegionCatalogueItem(t, c, prefix+"_region")

	created := c.DoJSON(t, http.MethodPost, "/api/vehicle-group-variants", map[string]any{
		"vehicle_group_id": groupID,
		"article_num":      TestID(prefix + "_article"),
		"is_base":          false,
		"year_from":        2021,
		"year_to":          2024,
		"region_code":      regionCode,
		"restyling_num":    1,
		"name_cache":       TestID(prefix + "_name"),
		"is_active":        true,
	}, http.StatusCreated)

	id := IntFromJSON(t, created, "id")
	t.Cleanup(func() {
		c.DeleteIgnore(t, fmt.Sprintf("/api/vehicle-group-variants/%d", id))
	})

	return id
}

func createVehicleBodyTypeCatalogueItem(t *testing.T, c *Client, prefix string) string {
	t.Helper()

	ensureCatalogueGroup(t, c, "body_type")

	itemCode := TestID(prefix)
	path := "/api/catalogue-items/body_type/" + itemCode
	c.DeleteIgnore(t, path)

	c.DoJSON(t, http.MethodPost, "/api/catalogue-items", map[string]any{
		"group_code": "body_type",
		"item_code":  itemCode,
		"name":       itemCode,
		"attrs":      map[string]any{},
		"sort_order": 100,
		"is_active":  true,
	}, http.StatusCreated)

	t.Cleanup(func() {
		c.DeleteIgnore(t, path)
	})

	return itemCode
}

func createVehicleRegionCatalogueItem(t *testing.T, c *Client, prefix string) string {
	t.Helper()

	ensureCatalogueGroup(t, c, "vehicle_region")

	itemCode := TestID(prefix)
	path := "/api/catalogue-items/vehicle_region/" + itemCode
	c.DeleteIgnore(t, path)

	c.DoJSON(t, http.MethodPost, "/api/catalogue-items", map[string]any{
		"group_code": "vehicle_region",
		"item_code":  itemCode,
		"name":       itemCode,
		"attrs":      map[string]any{},
		"sort_order": 100,
		"is_active":  true,
	}, http.StatusCreated)

	t.Cleanup(func() {
		c.DeleteIgnore(t, path)
	})

	return itemCode
}

func createVehicle(t *testing.T, c *Client, prefix string) int {
	t.Helper()

	created := c.DoJSON(t, http.MethodPost, "/api/vehicles", map[string]any{
		"brand": map[string]any{
			"name_lat":     "Toyota",
			"name_rus":     "Тойота",
			"default_name": "rus",
		},
		"model": map[string]any{
			"name_lat":     "Corolla",
			"name_rus":     "Королла",
			"default_name": "rus",
		},
		"generation": map[string]any{
			"num":        10,
			"num_rome":   "X",
			"code":       "E150",
			"descr_type": "code",
			"restyling": map[string]any{
				"code": "FL",
				"name": "Facelift",
			},
			"year_from": 2006,
			"year_to":   2013,
		},
		"region": map[string]any{
			"name":  "EU",
			"descr": "Europe",
		},
		"body": map[string]any{
			"code": "sedan",
			"name": "Седан",
			"body_type": map[string]any{
				"code": "sedan",
				"name": "Седан",
			},
		},
		"common_name": "Toyota Corolla X E150 sedan",
		"group_name": map[string]any{
			"group":     TestID(prefix + "_group"),
			"selection": "sedan",
		},
		"is_active": true,
	}, http.StatusCreated)
	id := IntFromJSON(t, created, "id")
	t.Cleanup(func() {
		c.DeleteIgnore(t, fmt.Sprintf("/api/vehicles/%d", id))
	})

	return id
}
