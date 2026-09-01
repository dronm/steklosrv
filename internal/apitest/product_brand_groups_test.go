//go:build integration

package apitest

import (
	"net/http"
	"testing"
)

func TestProductBrandGroupInitialValues(t *testing.T) {
	c := NewClient(t)
	c.Login(t)

	rows := fetchCollectionRows(t, c, "/api/product-brand-groups", 100)
	expected := map[int]string{
		1: "Стекла оригинальных производителей не из Китая и марок авто не из России",
		2: "Стекла группы брендов \"AGC Automotive\" и марок авто из России",
		3: "Стекла китайских брендов",
		4: "Стекла российских неоригинальных брендов",
	}
	found := make(map[int]string, len(expected))

	for _, rawRow := range rows {
		row, ok := rawRow.(map[string]any)
		if !ok {
			continue
		}

		id := IntFromJSON(t, row, "id")
		if _, required := expected[id]; !required {
			continue
		}
		name, _ := row["name"].(string)
		found[id] = name
	}

	for id, expectedName := range expected {
		if found[id] != expectedName {
			t.Fatalf("expected product brand group id=%d name=%q, got %q", id, expectedName, found[id])
		}
	}
}

func TestProductBrandGroupCRUD(t *testing.T) {
	c := NewClient(t)
	c.Login(t)

	RunGeneratedKeyCRUD(t, c, GeneratedKeyCRUDCase{
		Name:     "product brand group",
		BasePath: "/api/product-brand-groups",
		CreateBody: map[string]any{
			"name": TestID("PRODUCT_BRAND_GROUP"),
		},
		UpdateBody: map[string]any{
			"name": TestID("PRODUCT_BRAND_GROUP_UPDATED"),
		},
		KeyFromBody: func(t *testing.T, body map[string]any) string {
			t.Helper()

			id := IntFromJSON(t, body, "id")
			if id < 5 {
				t.Fatalf("expected generated product brand group id >= 5, got %d", id)
			}
			return IDKey(t, body)
		},
		CheckUpdated: func(t *testing.T, detail map[string]any) {
			t.Helper()

			if detail["name"] != TestID("PRODUCT_BRAND_GROUP_UPDATED") {
				t.Fatalf("expected updated product brand group name, got %v", detail["name"])
			}
		},
	})
}

func TestProductBrandGroupListRequiresPermissionProtectedRoute(t *testing.T) {
	c := NewClient(t)
	c.Login(t)

	c.DoJSON(
		t,
		http.MethodGet,
		"/api/product-brand-groups",
		nil,
		http.StatusOK,
	)
}
