//go:build integration

package apitest

import (
	"net/http"
	"testing"
)

func TestOriginalManufactureImportedValues(t *testing.T) {
	c := NewClient(t)
	c.Login(t)

	agcBrandID := productBrandIDByCode(t, c, "AGC")
	borBrandID := productBrandIDByCode(t, c, "БОР")

	tests := []struct {
		articleNum     string
		productBrandID int
	}{
		{articleNum: "4035168", productBrandID: agcBrandID},
		{articleNum: "4030733", productBrandID: borBrandID},
		{articleNum: "4179349", productBrandID: agcBrandID},
	}

	for _, test := range tests {
		detail := c.DoJSON(
			t,
			http.MethodGet,
			"/api/original-manufactures/"+test.articleNum,
			nil,
			http.StatusOK,
		)

		if detail["article_num"] != test.articleNum {
			t.Fatalf(
				"expected article_num=%q, got %v",
				test.articleNum,
				detail["article_num"],
			)
		}
		if IntFromJSON(t, detail, "product_brand_id") != test.productBrandID {
			t.Fatalf(
				"expected article %s product_brand_id=%d, got %v",
				test.articleNum,
				test.productBrandID,
				detail["product_brand_id"],
			)
		}
	}
}

func TestOriginalManufactureCRUD(t *testing.T) {
	c := NewClient(t)
	c.Login(t)

	agcBrandID := productBrandIDByCode(t, c, "AGC")
	borBrandID := productBrandIDByCode(t, c, "БОР")
	articleNum := TestID("original_manufacture")

	RunCRUD(t, c, CRUDCase{
		Name:     "original manufacture",
		BasePath: "/api/original-manufactures",
		Key:      articleNum,
		CreateBody: map[string]any{
			"article_num":      articleNum,
			"product_brand_id": agcBrandID,
		},
		UpdateBody: map[string]any{
			"product_brand_id": borBrandID,
		},
		CheckCreated: func(t *testing.T, detail map[string]any) {
			t.Helper()

			if detail["article_num"] != articleNum {
				t.Fatalf("expected article_num=%q, got %v", articleNum, detail["article_num"])
			}
			if IntFromJSON(t, detail, "product_brand_id") != agcBrandID {
				t.Fatalf(
					"expected product_brand_id=%d, got %v",
					agcBrandID,
					detail["product_brand_id"],
				)
			}
		},
		CheckUpdated: func(t *testing.T, detail map[string]any) {
			t.Helper()

			if IntFromJSON(t, detail, "product_brand_id") != borBrandID {
				t.Fatalf(
					"expected updated product_brand_id=%d, got %v",
					borBrandID,
					detail["product_brand_id"],
				)
			}
		},
	})
}

func productBrandIDByCode(t *testing.T, c *Client, code string) int {
	t.Helper()

	rows := fetchCollectionRows(t, c, "/api/product-brands", 500)
	for _, rawRow := range rows {
		row, ok := rawRow.(map[string]any)
		if !ok || row["code"] != code {
			continue
		}

		return IntFromJSON(t, row, "id")
	}

	t.Fatalf("product brand with code %q was not found", code)
	return 0
}
