//go:build integration

package apitest

import (
	"fmt"
	"net/http"
	"testing"
)

func TestProductKindInitialValues(t *testing.T) {
	c := NewClient(t)
	c.Login(t)

	response := c.DoJSON(
		t,
		http.MethodGet,
		"/api/product-kinds",
		nil,
		http.StatusOK,
	)

	rows, ok := response["rows"].([]any)
	if !ok {
		t.Fatalf("expected rows array, got %T", response["rows"])
	}

	expected := map[string]string{
		"windshield": "Ветровые",
		"rear_glass": "Задние",
		"side_glass": "Боковые",
		"moulding":   "Молдинги",
		"other":      "Прочие",
	}

	found := make(map[string]string, len(rows))
	for _, rawRow := range rows {
		row, ok := rawRow.(map[string]any)
		if !ok {
			continue
		}

		code, _ := row["code"].(string)
		name, _ := row["name"].(string)
		if _, required := expected[code]; required {
			found[code] = name
		}
	}

	for code, expectedName := range expected {
		if found[code] != expectedName {
			t.Fatalf("expected initial product kind %q with name %q, got %q", code, expectedName, found[code])
		}
	}
}

func TestProductKindCRUD(t *testing.T) {
	c := NewClient(t)
	c.Login(t)

	RunGeneratedKeyCRUD(t, c, GeneratedKeyCRUDCase{
		Name:     "product kind",
		BasePath: "/api/product-kinds",
		CreateBody: map[string]any{
			"code":          TestID("PRODUCT_KIND"),
			"name":          "Integration test kind",
			"photo_caption": "тестовое стекло",
			"sort_order":    100,
			"is_active":     true,
		},
		UpdateBody: map[string]any{
			"name":          "Updated integration test kind",
			"photo_caption": "изменённое стекло",
			"sort_order":    110,
			"is_active":     false,
		},
		KeyFromBody: IDKey,
		CheckUpdated: func(t *testing.T, detail map[string]any) {
			t.Helper()

			if detail["name"] != "Updated integration test kind" {
				t.Fatalf("expected updated product kind name, got %v", detail["name"])
			}
			if detail["photo_caption"] != "изменённое стекло" {
				t.Fatalf("expected editable product kind photo caption, got %v", detail["photo_caption"])
			}
			if IntFromJSON(t, detail, "sort_order") != 110 {
				t.Fatalf("expected product kind sort_order=110, got %v", detail["sort_order"])
			}
			if detail["is_active"] != false {
				t.Fatalf("expected product kind is_active=false, got %v", detail["is_active"])
			}
		},
	})
}

func createProductKind(t *testing.T, c *Client, prefix string) int {
	t.Helper()

	created := c.DoJSON(t, http.MethodPost, "/api/product-kinds", map[string]any{
		"code":       TestID(prefix),
		"name":       TestID(prefix),
		"sort_order": 100,
		"is_active":  true,
	}, http.StatusCreated)
	id := IntFromJSON(t, created, "id")
	t.Cleanup(func() {
		c.DeleteIgnore(t, fmt.Sprintf("/api/product-kinds/%d", id))
	})

	return id
}
