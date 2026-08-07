//go:build integration

package apitest

import (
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
	assertCatalogueValues(t, c, "/api/sun-strip-colors", "code", map[string]string{
		"BL": "голубая солнцезащитная полоса",
		"GN": "зелёная солнцезащитная полоса",
		"GY": "серая солнцезащитная полоса",
	})
	assertCatalogueFieldValues(t, c, "/api/sun-strip-colors", "code", "name_short", map[string]string{
		"BL": "голубая",
		"GN": "зелёная",
		"GY": "серая",
	})
	assertCatalogueValues(t, c, "/api/glass-colors", "code", map[string]string{
		"AB": "ламинированное, прозрачное, противоударное (5 слоев)",
		"CL": "ламинированое (триплекс), прозрачное",
	})
	assertCatalogueValues(t, c, "/api/glass-changes", "code", map[string]string{
		"1A": "изменение толщины стекла",
		"6Z": "изменение размеров",
	})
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
	RunCRUD(t, c, CRUDCase{
		Name:     "sun strip color",
		BasePath: "/api/sun-strip-colors",
		Key:      code,
		CreateBody: map[string]any{
			"code":             code,
			"name":             "Test strip color",
			"name_short":       "Test short color",
			"marketplace_name": "Test marketplace strip color",
		},
		UpdateBody: map[string]any{
			"name":             "Updated strip color",
			"name_short":       "Updated short color",
			"marketplace_name": "Updated marketplace strip color",
		},
		CheckUpdated: func(t *testing.T, detail map[string]any) {
			t.Helper()

			if detail["name"] != "Updated strip color" {
				t.Fatalf("expected updated strip color name, got %v", detail["name"])
			}
			if detail["name_short"] != "Updated short color" {
				t.Fatalf("expected updated short name, got %v", detail["name_short"])
			}
			if detail["marketplace_name"] != "Updated marketplace strip color" {
				t.Fatalf("expected updated marketplace name, got %v", detail["marketplace_name"])
			}
		},
	})
}

func TestGlassColorCRUD(t *testing.T) {
	c := NewClient(t)
	c.Login(t)

	code := TestID("glass_color")
	RunCRUD(t, c, CRUDCase{
		Name:     "glass color",
		BasePath: "/api/glass-colors",
		Key:      code,
		CreateBody: map[string]any{
			"code": code,
			"name": "Test glass color",
		},
		UpdateBody: map[string]any{
			"name": "Updated glass color",
		},
		CheckUpdated: func(t *testing.T, detail map[string]any) {
			t.Helper()

			if detail["name"] != "Updated glass color" {
				t.Fatalf("expected updated glass color name, got %v", detail["name"])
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
