//go:build integration

package apitest

import (
	"fmt"
	"net/http"
	"testing"
)

func TestGlassReferenceCatalogueInitialValues(t *testing.T) {
	c := NewClient(t)
	c.Login(t)

	assertCatalogueValues(t, c, "/api/suppliers", "name", map[string]string{
		"БСЗ":       "БСЗ",
		"Автотрейд": "Автотрейд",
		"Фуяо":      "Фуяо",
	})
	assertCatalogueValues(t, c, "/api/glass-manufacturing-types", "code", map[string]string{
		"laminated": "триплекс",
		"tempered":  "сталинит",
	})
	assertCatalogueValues(t, c, "/api/glass-mount-types", "code", map[string]string{
		"bonded":   "клеевое",
		"moulding": "в молдинг",
	})
	assertCatalogueValues(t, c, "/api/vehicle-steering-positions", "code", map[string]string{
		"R": "правый руль",
		"L": "левый руль",
	})
	assertSunStripColorValue(
		t,
		c,
		"BL",
		1,
		"A",
		"голубая солнцезащитная полоса",
		"голубая",
		"солнцезащитная полоса (оригинальный светофильтр), цвет - голубой с градиентом",
	)
	assertSunStripColorValue(
		t,
		c,
		"BZ",
		3,
		"A",
		"бронзовая солнцезащитная полоса",
		"бронзовая",
		"солнцезащитная полоса (светофильтр), цвет - бронзовый с градиентом",
	)
	assertSunStripColorValue(
		t,
		c,
		"YD",
		4,
		"A",
		"тёмно-серая солнцезащитная полоса",
		"тёмно-серая",
		"солнцезащитная полоса (светофильтр), цвет - тёмно-серый",
	)
	assertGlassColorValue(t, c, "BA", 1, "голубое, детермальное (защита от УФ-лучей), акустическое (шумоизоляция до 10 дБ)")
	assertGlassColorValue(t, c, "BA", 3, "голубое, детермальное (защита от УФ-лучей), акустическое (шумоизоляция до 8 дБ)")
	assertGlassColorValue(t, c, "GN", 4, "ламинированое (триплекс), зелёное")
	assertCatalogueValues(t, c, "/api/eurocode-glass-types", "code", map[string]string{
		"A": "Ветровое стекло",
		"B": "Заднее стекло",
		"C": "Панорамное ветровое стекло",
		"D": "Фурнитура ветрового стекла",
		"E": "Фурнитура заднего стекла",
		"F": "Плоское боковое стекло",
		"G": "Стекло крыши",
		"H": "Фурнитура плоского бокового стекла",
		"L": "Левое боковое стекло",
		"M": "Фурнитура левого бокового стекла",
		"R": "Правое боковое стекло",
		"T": "Фурнитура правого бокового стекла",
	})
	for code, expectedName := range map[string]string{
		"1A": "изменение толщины",
		"5A": "изменение толщины",
		"6A": "вырез (прозрачное окно) в плёнке под датчики в атермальном стекле",
		"9A": "вырез (прозрачное окно) в плёнке под датчики в атермальном стекле",
		"5I": "изменение шелкографии, крепежа под салонное зеркало заднего вида и дополнительного оборудования",
		"5T": "изменение датчиков (света/дождя/запотевания)",
		"6T": "изменение шелкографии и датчиков (света/дождя/запотевания)",
		"6Z": "незначительное изменение размеров",
		"9Z": "незначительное изменение размеров",
	} {
		assertGlassChangeValue(t, c, code, expectedName)
	}
	assertCatalogueValues(t, c, "/api/glass-features", "code", map[string]string{
		"light_sensor": "датчик света",
		"rain_sensor":  "датчик дождя",
	})
}

func TestSupplierCRUD(t *testing.T) {
	c := NewClient(t)
	c.Login(t)

	RunGeneratedKeyCRUD(t, c, GeneratedKeyCRUDCase{
		Name:     "supplier",
		BasePath: "/api/suppliers",
		CreateBody: map[string]any{
			"name": TestID("supplier"),
		},
		UpdateBody: map[string]any{
			"name": TestID("supplier_updated"),
		},
		KeyFromBody: IDKey,
		CheckUpdated: func(t *testing.T, detail map[string]any) {
			t.Helper()

			if detail["name"] != TestID("supplier_updated") {
				t.Fatalf("expected updated supplier name, got %v", detail["name"])
			}
		},
	})
}

func TestCountryCRUD(t *testing.T) {
	c := NewClient(t)
	c.Login(t)

	RunGeneratedKeyCRUD(t, c, GeneratedKeyCRUDCase{
		Name:     "country",
		BasePath: "/api/countries",
		CreateBody: map[string]any{
			"name": TestID("country"),
		},
		UpdateBody: map[string]any{
			"name": TestID("country_updated"),
		},
		KeyFromBody: IDKey,
		CheckUpdated: func(t *testing.T, detail map[string]any) {
			t.Helper()

			if detail["name"] != TestID("country_updated") {
				t.Fatalf("expected updated country name, got %v", detail["name"])
			}
		},
	})
}

func TestGlassManufacturingTypeCRUD(t *testing.T) {
	c := NewClient(t)
	c.Login(t)

	code := TestID("glass_manufacturing_type")
	RunCRUD(t, c, CRUDCase{
		Name:     "glass manufacturing type",
		BasePath: "/api/glass-manufacturing-types",
		Key:      code,
		CreateBody: map[string]any{
			"code": code,
			"name": "Test manufacturing type",
		},
		UpdateBody: map[string]any{
			"name": "Updated manufacturing type",
		},
		CheckUpdated: func(t *testing.T, detail map[string]any) {
			t.Helper()

			if detail["name"] != "Updated manufacturing type" {
				t.Fatalf("expected updated manufacturing type name, got %v", detail["name"])
			}
		},
	})
}

func TestGlassMountTypeCRUD(t *testing.T) {
	c := NewClient(t)
	c.Login(t)

	code := TestID("glass_mount_type")
	RunCRUD(t, c, CRUDCase{
		Name:     "glass mount type",
		BasePath: "/api/glass-mount-types",
		Key:      code,
		CreateBody: map[string]any{
			"code": code,
			"name": "Test mount type",
		},
		UpdateBody: map[string]any{
			"name": "Updated mount type",
		},
		CheckUpdated: func(t *testing.T, detail map[string]any) {
			t.Helper()

			if detail["name"] != "Updated mount type" {
				t.Fatalf("expected updated mount type name, got %v", detail["name"])
			}
		},
	})
}

func TestVehicleSteeringPositionCRUD(t *testing.T) {
	c := NewClient(t)
	c.Login(t)

	code := TestID("steering_position")
	RunCRUD(t, c, CRUDCase{
		Name:     "vehicle steering position",
		BasePath: "/api/vehicle-steering-positions",
		Key:      code,
		CreateBody: map[string]any{
			"code": code,
			"name": "Test steering position",
		},
		UpdateBody: map[string]any{
			"name": "Updated steering position",
		},
		CheckUpdated: func(t *testing.T, detail map[string]any) {
			t.Helper()

			if detail["name"] != "Updated steering position" {
				t.Fatalf("expected updated steering position name, got %v", detail["name"])
			}
		},
	})
}

func TestSunStripColorCRUD(t *testing.T) {
	c := NewClient(t)
	c.Login(t)

	code := TestID("sun_strip_color")
	created := c.DoJSON(t, http.MethodPost, "/api/sun-strip-colors", map[string]any{
		"code":                     code,
		"product_brand_group_id":   1,
		"eurocode_glass_type_code": "A",
		"name":                     "Test strip color",
		"name_short":               "Test short color",
		"marketplace_name":         "Test marketplace strip color",
	}, http.StatusCreated)
	id := IntFromJSON(t, created, "id")
	t.Cleanup(func() {
		c.DeleteIgnore(t, fmt.Sprintf("/api/sun-strip-colors/%d", id))
	})

	path := fmt.Sprintf("/api/sun-strip-colors/%d", id)
	detail := c.DoJSON(t, http.MethodGet, path, nil, http.StatusOK)
	if detail["code"] != code {
		t.Fatalf("expected code %q, got %v", code, detail["code"])
	}
	if IntFromJSON(t, detail, "product_brand_group_id") != 1 {
		t.Fatalf("expected product_brand_group_id=1, got %v", detail["product_brand_group_id"])
	}
	if detail["eurocode_glass_type_code"] != "A" {
		t.Fatalf("expected Eurocode glass type A, got %v", detail["eurocode_glass_type_code"])
	}

	c.DoJSON(t, http.MethodPatch, path, map[string]any{
		"name":             "Updated strip color",
		"name_short":       "Updated short color",
		"marketplace_name": "Updated marketplace strip color",
	}, http.StatusOK)

	detail = c.DoJSON(t, http.MethodGet, path, nil, http.StatusOK)
	if detail["name"] != "Updated strip color" {
		t.Fatalf("expected updated strip color name, got %v", detail["name"])
	}
	if detail["name_short"] != "Updated short color" {
		t.Fatalf("expected updated short name, got %v", detail["name_short"])
	}
	if detail["marketplace_name"] != "Updated marketplace strip color" {
		t.Fatalf("expected updated marketplace name, got %v", detail["marketplace_name"])
	}
}

func TestGlassColorCRUD(t *testing.T) {
	c := NewClient(t)
	c.Login(t)

	code := TestID("glass_color")
	group1 := c.DoJSON(t, http.MethodPost, "/api/glass-colors", map[string]any{
		"code":                     code,
		"product_group_id":         1,
		"eurocode_glass_type_code": "A",
		"name":                     "Group 1 windshield color",
	}, http.StatusCreated)
	group1ID := IntFromJSON(t, group1, "id")
	t.Cleanup(func() {
		c.DeleteIgnore(t, fmt.Sprintf("/api/glass-colors/%d", group1ID))
	})

	group2 := c.DoJSON(t, http.MethodPost, "/api/glass-colors", map[string]any{
		"code":                     code,
		"product_group_id":         2,
		"eurocode_glass_type_code": "A",
		"name":                     "Group 2 windshield color",
	}, http.StatusCreated)
	group2ID := IntFromJSON(t, group2, "id")
	t.Cleanup(func() {
		c.DeleteIgnore(t, fmt.Sprintf("/api/glass-colors/%d", group2ID))
	})

	rear := c.DoJSON(t, http.MethodPost, "/api/glass-colors", map[string]any{
		"code":                     code,
		"product_group_id":         1,
		"eurocode_glass_type_code": "B",
		"name":                     "Group 1 rear color",
	}, http.StatusCreated)
	rearID := IntFromJSON(t, rear, "id")
	t.Cleanup(func() {
		c.DeleteIgnore(t, fmt.Sprintf("/api/glass-colors/%d", rearID))
	})

	group1Path := fmt.Sprintf("/api/glass-colors/%d", group1ID)
	group2Path := fmt.Sprintf("/api/glass-colors/%d", group2ID)

	group1 = c.DoJSON(t, http.MethodGet, group1Path, nil, http.StatusOK)
	if group1["name"] != "Group 1 windshield color" {
		t.Fatalf("expected group 1 name, got %v", group1["name"])
	}
	if IntFromJSON(t, group1, "product_group_id") != 1 {
		t.Fatalf("expected product_group_id 1, got %v", group1["product_group_id"])
	}
	if group1["eurocode_glass_type_code"] != "A" {
		t.Fatalf("expected glass type A, got %v", group1["eurocode_glass_type_code"])
	}

	c.DoJSON(t, http.MethodPatch, group1Path, map[string]any{
		"name": "Updated group 1 color",
	}, http.StatusOK)

	group1 = c.DoJSON(t, http.MethodGet, group1Path, nil, http.StatusOK)
	if group1["name"] != "Updated group 1 color" {
		t.Fatalf("expected updated group 1 name, got %v", group1["name"])
	}
	group2 = c.DoJSON(t, http.MethodGet, group2Path, nil, http.StatusOK)
	if group2["name"] != "Group 2 windshield color" {
		t.Fatalf("group 2 row changed unexpectedly: %v", group2["name"])
	}
}

func TestEurocodeGlassTypeCRUD(t *testing.T) {
	c := NewClient(t)
	c.Login(t)

	RunCRUD(t, c, CRUDCase{
		Name:     "Eurocode glass type",
		BasePath: "/api/eurocode-glass-types",
		Key:      "Q",
		CreateBody: map[string]any{
			"code":              "Q",
			"name":              "Тестовый тип стекла",
			"product_kind_code": "other",
			"is_glass":          true,
			"is_fitting":        false,
			"sort_order":        9999,
		},
		UpdateBody: map[string]any{
			"name": "Обновленный тестовый тип стекла",
		},
		CheckUpdated: func(t *testing.T, detail map[string]any) {
			t.Helper()
			if detail["name"] != "Обновленный тестовый тип стекла" {
				t.Fatalf("expected updated Eurocode glass type name, got %v", detail["name"])
			}
		},
	})
}

func TestGlassChangeCRUD(t *testing.T) {
	c := NewClient(t)
	c.Login(t)

	code := TestID("glass_change")
	RunCRUD(t, c, CRUDCase{
		Name:     "glass change",
		BasePath: "/api/glass-changes",
		Key:      code,
		CreateBody: map[string]any{
			"code": code,
			"name": "Test glass change",
		},
		UpdateBody: map[string]any{
			"name": "Updated glass change",
		},
		CheckUpdated: func(t *testing.T, detail map[string]any) {
			t.Helper()

			if detail["name"] != "Updated glass change" {
				t.Fatalf("expected updated glass change name, got %v", detail["name"])
			}
		},
	})
}

func TestGlassFeatureCRUD(t *testing.T) {
	c := NewClient(t)
	c.Login(t)

	code := TestID("glass_feature")
	RunCRUD(t, c, CRUDCase{
		Name:     "glass feature",
		BasePath: "/api/glass-features",
		Key:      code,
		CreateBody: map[string]any{
			"code":               code,
			"name_short":         "Test feature",
			"name":               "Test glass feature",
			"description":        "Test glass feature description",
			"summary_section":    "option",
			"summary_sort_order": 1000,
		},
		UpdateBody: map[string]any{
			"name_short":         "Updated feature",
			"name":               "Updated glass feature",
			"description":        "Updated glass feature description",
			"summary_section":    "camera",
			"summary_sort_order": 2001,
		},
		CheckUpdated: func(t *testing.T, detail map[string]any) {
			t.Helper()

			if detail["name_short"] != "Updated feature" {
				t.Fatalf("expected updated short name, got %v", detail["name_short"])
			}
			if detail["name"] != "Updated glass feature" {
				t.Fatalf("expected updated glass feature name, got %v", detail["name"])
			}
			if detail["description"] != "Updated glass feature description" {
				t.Fatalf("expected updated description, got %v", detail["description"])
			}
			if detail["summary_section"] != "camera" {
				t.Fatalf("expected updated summary section, got %v", detail["summary_section"])
			}
			if IntFromJSON(t, detail, "summary_sort_order") != 2001 {
				t.Fatalf("expected updated summary sort order, got %v", detail["summary_sort_order"])
			}
		},
	})
}

func assertSunStripColorValue(
	t *testing.T,
	c *Client,
	code string,
	productBrandGroupID int,
	eurocodeGlassTypeCode string,
	expectedName string,
	expectedNameShort string,
	expectedMarketplaceName string,
) {
	t.Helper()

	response := c.DoJSON(t, http.MethodGet, "/api/sun-strip-colors?count=1000", nil, http.StatusOK)
	rows, ok := response["rows"].([]any)
	if !ok {
		t.Fatalf("/api/sun-strip-colors: expected rows array, got %T", response["rows"])
	}

	for _, rawRow := range rows {
		row, ok := rawRow.(map[string]any)
		if !ok || row["code"] != code {
			continue
		}
		if IntFromJSON(t, row, "product_brand_group_id") != productBrandGroupID {
			continue
		}
		if row["eurocode_glass_type_code"] != eurocodeGlassTypeCode {
			continue
		}
		if row["name"] != expectedName {
			t.Fatalf("sun-strip color %s/%d/%s: expected name %q, got %v", code, productBrandGroupID, eurocodeGlassTypeCode, expectedName, row["name"])
		}
		if row["name_short"] != expectedNameShort {
			t.Fatalf("sun-strip color %s/%d/%s: expected short name %q, got %v", code, productBrandGroupID, eurocodeGlassTypeCode, expectedNameShort, row["name_short"])
		}
		if row["marketplace_name"] != expectedMarketplaceName {
			t.Fatalf("sun-strip color %s/%d/%s: expected marketplace name %q, got %v", code, productBrandGroupID, eurocodeGlassTypeCode, expectedMarketplaceName, row["marketplace_name"])
		}
		return
	}

	t.Fatalf("sun-strip color %s/%d/%s not found", code, productBrandGroupID, eurocodeGlassTypeCode)
}

func assertGlassColorValue(
	t *testing.T,
	c *Client,
	code string,
	productGroupID int,
	expectedName string,
) {
	t.Helper()

	response := c.DoJSON(t, http.MethodGet, "/api/glass-colors?count=1000", nil, http.StatusOK)
	rows, ok := response["rows"].([]any)
	if !ok {
		t.Fatalf("/api/glass-colors: expected rows array, got %T", response["rows"])
	}

	for _, rawRow := range rows {
		row, ok := rawRow.(map[string]any)
		if !ok || row["code"] != code {
			continue
		}
		if IntFromJSON(t, row, "product_group_id") != productGroupID {
			continue
		}
		if row["eurocode_glass_type_code"] != "A" {
			continue
		}
		if row["name"] != expectedName {
			t.Fatalf(
				"glass color %s/%d: expected name %q, got %v",
				code,
				productGroupID,
				expectedName,
				row["name"],
			)
		}
		return
	}

	t.Fatalf("glass color %s/%d not found", code, productGroupID)
}

func assertGlassChangeValue(t *testing.T, c *Client, code string, expectedName string) {
	t.Helper()

	detail := c.DoJSON(
		t,
		http.MethodGet,
		"/api/glass-changes/"+code,
		nil,
		http.StatusOK,
	)
	if detail["code"] != code {
		t.Fatalf("glass change %s: expected code %q, got %v", code, code, detail["code"])
	}
	if detail["name"] != expectedName {
		t.Fatalf(
			"glass change %s: expected name %q, got %v",
			code,
			expectedName,
			detail["name"],
		)
	}
}

func assertCatalogueValues(
	t *testing.T,
	c *Client,
	path string,
	keyField string,
	expected map[string]string,
) {
	t.Helper()

	assertCatalogueFieldValues(t, c, path, keyField, "name", expected)
}

func assertCatalogueFieldValues(
	t *testing.T,
	c *Client,
	path string,
	keyField string,
	valueField string,
	expected map[string]string,
) {
	t.Helper()

	response := c.DoJSON(t, http.MethodGet, path, nil, http.StatusOK)
	rows, ok := response["rows"].([]any)
	if !ok {
		t.Fatalf("%s: expected rows array, got %T", path, response["rows"])
	}

	found := make(map[string]string, len(rows))
	for _, rawRow := range rows {
		row, ok := rawRow.(map[string]any)
		if !ok {
			continue
		}

		key, _ := row[keyField].(string)
		value, _ := row[valueField].(string)
		if _, required := expected[key]; required {
			found[key] = value
		}
	}

	for key, expectedValue := range expected {
		if found[key] != expectedValue {
			t.Fatalf(
				"%s: expected %q with %s %q, got %q",
				path,
				key,
				valueField,
				expectedValue,
				found[key],
			)
		}
	}
}
