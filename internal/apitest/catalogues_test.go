//go:build integration

package apitest

import (
	"net/http"
	"testing"
)

func TestCountryCatalogueItemCRUD(t *testing.T) {
	c := NewClient(t)
	c.Login(t)

	ensureCatalogueGroup(t, c, "country")

	itemCode := TestID("country")

	RunCRUD(t, c, CRUDCase{
		Name:     "country catalogue item",
		BasePath: "/api/catalogue-items",
		Key:      "country/" + itemCode,
		CreateBody: map[string]any{
			"group_code": "country",
			"item_code":  itemCode,
			"name":       TestID("country"),
			"attrs":      map[string]any{},
			"sort_order": 100,
			"is_active":  true,
		},
		UpdateBody: map[string]any{
			"name": TestID("country_updated"),
		},
		CheckUpdated: func(t *testing.T, detail map[string]any) {
			t.Helper()

			if detail["name"] != TestID("country_updated") {
				t.Fatalf("expected updated country name, got %v", detail["name"])
			}
		},
	})
}

func TestMarketPlaceCRUD(t *testing.T) {
	c := NewClient(t)
	c.Login(t)

	code := TestID("marketplace")

	RunCRUD(t, c, CRUDCase{
		Name:     "marketplace",
		BasePath: "/api/marketplaces",
		Key:      code,
		CreateBody: map[string]any{
			"code":        code,
			"name":        "Test marketplace",
			"description": "Created by integration test",
			"is_active":   true,
			"sort_order":  100,
		},
		UpdateBody: map[string]any{
			"name": "Updated marketplace",
		},
		CheckUpdated: func(t *testing.T, detail map[string]any) {
			t.Helper()

			if detail["name"] != "Updated marketplace" {
				t.Fatalf("expected updated marketplace name, got %v", detail["name"])
			}
		},
	})
}

func TestMarketPlaceTemplateCRUD(t *testing.T) {
	c := NewClient(t)
	c.Login(t)

	marketplaceCode := createMarketPlace(t, c, "marketplace_template_parent")
	templateCode := TestID("marketplace_template")

	RunCRUD(t, c, CRUDCase{
		Name:     "marketplace template",
		BasePath: "/api/marketplace-templates",
		Key:      templateCode,
		CreateBody: map[string]any{
			"code":                 templateCode,
			"marketplace_code":     marketplaceCode,
			"name":                 "Test template",
			"description":          "Created by integration test",
			"title_template":       "{{.Name}}",
			"description_template": "{{.Description}}",
			"attrs":                map[string]any{},
			"is_default":           false,
			"is_active":            true,
			"sort_order":           100,
		},
		UpdateBody: map[string]any{
			"name": "Updated template",
		},
		CheckUpdated: func(t *testing.T, detail map[string]any) {
			t.Helper()

			if detail["name"] != "Updated template" {
				t.Fatalf("expected updated template name, got %v", detail["name"])
			}
		},
	})
}

func TestCatalogueGroupCRUD(t *testing.T) {
	c := NewClient(t)
	c.Login(t)

	code := TestID("catalogue_group")

	RunCRUD(t, c, CRUDCase{
		Name:     "catalogue group",
		BasePath: "/api/catalogue-groups",
		Key:      code,
		CreateBody: map[string]any{
			"code":         code,
			"name":         "Test catalogue group",
			"description":  "Created by integration test",
			"source_sheet": "apitest",
			"source_range": "A1:B2",
			"sort_order":   100,
			"is_active":    true,
		},
		UpdateBody: map[string]any{
			"name": "Updated catalogue group",
		},
		CheckUpdated: func(t *testing.T, detail map[string]any) {
			t.Helper()

			if detail["name"] != "Updated catalogue group" {
				t.Fatalf("expected updated catalogue group name, got %v", detail["name"])
			}
		},
	})
}

func TestCatalogueItemCRUD(t *testing.T) {
	c := NewClient(t)
	c.Login(t)

	groupCode := createCatalogueGroup(t, c, "catalogue_item_parent")
	itemCode := TestID("catalogue_item")

	RunCRUD(t, c, CRUDCase{
		Name:     "catalogue item",
		BasePath: "/api/catalogue-items",
		Key:      groupCode + "/" + itemCode,
		CreateBody: map[string]any{
			"group_code":        groupCode,
			"item_code":         itemCode,
			"name":              "Test catalogue item",
			"short_name":        "Item",
			"description":       "Created by integration test",
			"marketplace_label": "Marketplace item",
			"attrs":             map[string]any{},
			"sort_order":        100,
			"is_active":         true,
		},
		UpdateBody: map[string]any{
			"name": "Updated catalogue item",
		},
		CheckUpdated: func(t *testing.T, detail map[string]any) {
			t.Helper()

			if detail["name"] != "Updated catalogue item" {
				t.Fatalf("expected updated catalogue item name, got %v", detail["name"])
			}
		},
	})
}

func TestCatalogueItemDeleteKeepsSibling(t *testing.T) {
	c := NewClient(t)
	c.Login(t)

	ensureCatalogueGroup(t, c, "vehicle_region")

	firstCode := TestID("vehicle_region_delete_first")
	secondCode := TestID("vehicle_region_delete_second")
	firstPath := "/api/catalogue-items/vehicle_region/" + firstCode
	secondPath := "/api/catalogue-items/vehicle_region/" + secondCode

	createItem := func(itemCode string) {
		t.Helper()

		c.DoJSON(t, http.MethodPost, "/api/catalogue-items", map[string]any{
			"group_code": "vehicle_region",
			"item_code":  itemCode,
			"name":       itemCode,
			"attrs":      map[string]any{},
			"sort_order": 100,
			"is_active":  true,
		}, http.StatusCreated)
	}

	createItem(firstCode)
	createItem(secondCode)

	t.Cleanup(func() {
		c.DeleteIgnore(t, firstPath)
		c.DeleteIgnore(t, secondPath)
	})

	c.DoJSON(t, http.MethodDelete, firstPath, nil, http.StatusOK)
	c.DoJSON(t, http.MethodGet, firstPath, nil, http.StatusNotFound)
	c.DoJSON(t, http.MethodGet, secondPath, nil, http.StatusOK)
}

func TestTextBlockCRUD(t *testing.T) {
	c := NewClient(t)
	c.Login(t)

	code := TestID("text_block")

	RunCRUD(t, c, CRUDCase{
		Name:     "text block",
		BasePath: "/api/text-blocks",
		Key:      code,
		CreateBody: map[string]any{
			"code":           code,
			"placement_code": "product_description",
			"name":           "Test text block",
			"body":           "Initial text block body",
			"attrs":          map[string]any{},
			"is_active":      true,
			"sort_order":     100,
		},
		UpdateBody: map[string]any{
			"body": "Updated text block body",
		},
		CheckUpdated: func(t *testing.T, detail map[string]any) {
			t.Helper()

			if detail["body"] != "Updated text block body" {
				t.Fatalf("expected updated text block body, got %v", detail["body"])
			}
		},
	})
}

func createMarketPlace(t *testing.T, c *Client, prefix string) string {
	t.Helper()

	code := TestID(prefix)
	path := "/api/marketplaces/" + code
	c.DeleteIgnore(t, path)

	c.DoJSON(t, http.MethodPost, "/api/marketplaces", map[string]any{
		"code":        code,
		"name":        code,
		"description": "Created by integration test",
		"is_active":   true,
		"sort_order":  100,
	}, http.StatusCreated)

	t.Cleanup(func() {
		c.DeleteIgnore(t, path)
	})

	return code
}

func createCatalogueGroup(t *testing.T, c *Client, prefix string) string {
	t.Helper()

	code := TestID(prefix)
	path := "/api/catalogue-groups/" + code
	c.DeleteIgnore(t, path)

	c.DoJSON(t, http.MethodPost, "/api/catalogue-groups", map[string]any{
		"code":       code,
		"name":       code,
		"sort_order": 100,
		"is_active":  true,
	}, http.StatusCreated)

	t.Cleanup(func() {
		c.DeleteIgnore(t, path)
	})

	return code
}

func createCountryCatalogueItem(t *testing.T, c *Client, prefix string) string {
	t.Helper()

	ensureCatalogueGroup(t, c, "country")

	itemCode := TestID(prefix)
	path := "/api/catalogue-items/country/" + itemCode
	c.DeleteIgnore(t, path)

	c.DoJSON(t, http.MethodPost, "/api/catalogue-items", map[string]any{
		"group_code": "country",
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

func ensureCatalogueGroup(t *testing.T, c *Client, code string) {
	t.Helper()

	path := "/api/catalogue-groups/" + code
	status, body := c.Status(t, http.MethodGet, path, nil)
	if status == http.StatusOK {
		return
	}
	if status != http.StatusNotFound {
		t.Fatalf("GET %s: expected HTTP %d or %d, got %d\nbody: %s", path, http.StatusOK, http.StatusNotFound, status, body)
	}

	c.DoJSON(t, http.MethodPost, "/api/catalogue-groups", map[string]any{
		"code":       code,
		"name":       code,
		"sort_order": 100,
		"is_active":  true,
	}, http.StatusCreated)
}
