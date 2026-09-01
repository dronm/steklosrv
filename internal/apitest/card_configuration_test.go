//go:build integration

package apitest

import (
	"fmt"
	"net/http"
	"testing"
)

func TestCardConfigurationCRUD(t *testing.T) {
	c := NewClient(t)
	c.Login(t)

	marketplaceCode := createMarketPlace(t, c, "card_configuration_marketplace")
	productKindID := createProductKind(t, c, "card_configuration_product_kind")

	templateCode := TestID("card_template")
	createdTemplate := c.DoJSON(t, http.MethodPost, "/api/card-templates", map[string]any{
		"code":             templateCode,
		"name":             "Integration card template",
		"description":      "Template created by integration test",
		"marketplace_code": marketplaceCode,
		"product_kind_id":  productKindID,
		"is_active":        true,
	}, http.StatusCreated)
	templateID := IntFromJSON(t, createdTemplate, "id")
	templatePath := fmt.Sprintf("/api/card-templates/%d", templateID)
	t.Cleanup(func() {
		c.DeleteIgnore(t, templatePath)
	})

	template := c.DoJSON(t, http.MethodGet, templatePath, nil, http.StatusOK)
	revision := IntFromJSON(t, template, "revision")
	if revision != 1 {
		t.Fatalf("expected initial card template revision 1, got %d", revision)
	}
	requireCardConfigurationListRowByID(t, c, "/api/card-templates", templateID)

	blockCode := TestID("card_block")
	createdBlock := c.DoJSON(t, http.MethodPost, "/api/card-blocks", map[string]any{
		"code":        blockCode,
		"name":        "Integration base description",
		"description": "Reusable card block created by integration test",
		"is_active":   true,
	}, http.StatusCreated)
	blockID := IntFromJSON(t, createdBlock, "id")
	blockPath := fmt.Sprintf("/api/card-blocks/%d", blockID)
	t.Cleanup(func() {
		c.DeleteIgnore(t, blockPath)
	})

	c.DoJSON(t, http.MethodGet, blockPath, nil, http.StatusOK)
	requireCardConfigurationListRowByID(t, c, "/api/card-blocks", blockID)

	templateBlockPath := fmt.Sprintf(
		"/api/card-template-blocks/%d/%d",
		templateID,
		blockID,
	)
	c.DoJSON(t, http.MethodPost, "/api/card-template-blocks", map[string]any{
		"card_template_id": templateID,
		"card_block_id":    blockID,
		"output_field":     "description",
		"sort_order":       100,
		"separator_before": "\n\n",
	}, http.StatusCreated)
	t.Cleanup(func() {
		c.DeleteIgnore(t, templateBlockPath)
	})

	c.DoJSON(t, http.MethodGet, templateBlockPath, nil, http.StatusOK)
	c.DoJSON(t, http.MethodGet, "/api/card-template-blocks", nil, http.StatusOK)
	revision = requireCardTemplateRevisionGreaterThan(t, c, templatePath, revision)

	createdLine := c.DoJSON(t, http.MethodPost, "/api/card-block-lines", map[string]any{
		"card_block_id": blockID,
		"code":          TestID("card_line"),
		"name":          "Integration introduction line",
		"sort_order":    100,
		"text_template": "Стекло {{ product.brand.name }}",
		"renderer_code": "glass_intro",
		"condition": map[string]any{
			"all": []any{
				map[string]any{
					"field": "product.is_active",
					"op":    "eq",
					"value": true,
				},
			},
		},
		"params": map[string]any{
			"separator": " ",
		},
		"selection_group": "introduction",
		"priority":        10,
		"is_active":       true,
	}, http.StatusCreated)
	lineID := IntFromJSON(t, createdLine, "id")
	linePath := fmt.Sprintf("/api/card-block-lines/%d", lineID)
	t.Cleanup(func() {
		c.DeleteIgnore(t, linePath)
	})

	c.DoJSON(t, http.MethodGet, linePath, nil, http.StatusOK)
	lineListRow := requireCardConfigurationListRowByID(t, c, "/api/card-block-lines", lineID)
	if IntFromJSON(t, lineListRow, "card_block_id") != blockID {
		t.Fatalf("expected card block line block id %d, got %#v", blockID, lineListRow)
	}
	revision = requireCardTemplateRevisionGreaterThan(t, c, templatePath, revision)

	c.DoJSON(t, http.MethodPatch, linePath, map[string]any{
		"name":          "Updated integration introduction line",
		"text_template": "Обновлённое стекло {{ product.brand.name }}",
		"condition": map[string]any{
			"all": []any{},
		},
		"params": map[string]any{
			"separator": " — ",
		},
		"priority": 20,
	}, http.StatusOK)
	updatedLine := c.DoJSON(t, http.MethodGet, linePath, nil, http.StatusOK)
	if StringFromJSON(t, updatedLine, "name") != "Updated integration introduction line" {
		t.Fatalf("card block line update was not returned: %#v", updatedLine)
	}
	revision = requireCardTemplateRevisionGreaterThan(t, c, templatePath, revision)

	c.DoJSON(t, http.MethodPatch, blockPath, map[string]any{
		"name": "Updated integration base description",
	}, http.StatusOK)
	revision = requireCardTemplateRevisionGreaterThan(t, c, templatePath, revision)

	c.DoJSON(t, http.MethodPatch, templateBlockPath, map[string]any{
		"output_field":     "title",
		"sort_order":       10,
		"separator_before": "",
	}, http.StatusOK)
	updatedTemplateBlock := c.DoJSON(t, http.MethodGet, templateBlockPath, nil, http.StatusOK)
	if StringFromJSON(t, updatedTemplateBlock, "output_field") != "title" {
		t.Fatalf("card template block update was not returned: %#v", updatedTemplateBlock)
	}
	revision = requireCardTemplateRevisionGreaterThan(t, c, templatePath, revision)

	c.DoJSON(t, http.MethodPatch, templatePath, map[string]any{
		"name":        "Updated integration card template",
		"description": "Updated template description",
	}, http.StatusOK)
	updatedTemplate := c.DoJSON(t, http.MethodGet, templatePath, nil, http.StatusOK)
	if StringFromJSON(t, updatedTemplate, "name") != "Updated integration card template" {
		t.Fatalf("card template update was not returned: %#v", updatedTemplate)
	}
	requireCardTemplateRevisionGreaterThan(t, c, templatePath, revision)

	c.DoJSON(t, http.MethodDelete, linePath, nil, http.StatusOK)
	c.DoJSON(t, http.MethodGet, linePath, nil, http.StatusNotFound)
	c.DoJSON(t, http.MethodDelete, templateBlockPath, nil, http.StatusOK)
	c.DoJSON(t, http.MethodGet, templateBlockPath, nil, http.StatusNotFound)
	c.DoJSON(t, http.MethodDelete, blockPath, nil, http.StatusOK)
	c.DoJSON(t, http.MethodGet, blockPath, nil, http.StatusNotFound)
	c.DoJSON(t, http.MethodDelete, templatePath, nil, http.StatusOK)
	c.DoJSON(t, http.MethodGet, templatePath, nil, http.StatusNotFound)
}

func requireCardTemplateRevisionGreaterThan(
	t *testing.T,
	c *Client,
	templatePath string,
	previous int,
) int {
	t.Helper()

	template := c.DoJSON(t, http.MethodGet, templatePath, nil, http.StatusOK)
	revision := IntFromJSON(t, template, "revision")
	if revision <= previous {
		t.Fatalf("expected card template revision greater than %d, got %d", previous, revision)
	}

	return revision
}

func requireCardConfigurationListRowByID(
	t *testing.T,
	c *Client,
	path string,
	id int,
) map[string]any {
	t.Helper()

	response := c.DoJSON(t, http.MethodGet, path, nil, http.StatusOK)
	rawRows, ok := response["rows"].([]any)
	if !ok {
		t.Fatalf("GET %s: expected rows array, got %T", path, response["rows"])
	}
	for _, rawRow := range rawRows {
		row, ok := rawRow.(map[string]any)
		if !ok {
			continue
		}
		if IntFromJSON(t, row, "id") == id {
			return row
		}
	}

	t.Fatalf("GET %s: expected row with id %d", path, id)
	return nil
}
