//go:build integration

package apitest

import (
	"fmt"
	"net/http"
	"testing"
)

func TestProductBrandArticleCRUDWithEmptyArticle(t *testing.T) {
	c := NewClient(t)
	c.Login(t)

	productID := createProduct(t, c, "PRODUCT_BRAND_ARTICLE")
	productBrandID := createProductBrand(t, c, "PRODUCT_BRAND_ARTICLE_ALT_BRAND")
	articleNum := TestID("PRODUCT_BRAND_ARTICLE_NUM")

	created := c.DoJSON(
		t,
		http.MethodPost,
		"/api/product-brand-articles",
		map[string]any{
			"product_id":       productID,
			"product_brand_id": productBrandID,
			"article_num":      nil,
		},
		http.StatusCreated,
	)
	id := IntFromJSON(t, created, "id")
	t.Cleanup(func() {
		c.DeleteIgnore(t, fmt.Sprintf("/api/product-brand-articles/%d", id))
	})

	detail := c.DoJSON(
		t,
		http.MethodGet,
		fmt.Sprintf("/api/product-brand-articles/%d", id),
		nil,
		http.StatusOK,
	)
	if detail["article_num"] != nil {
		t.Fatalf("expected empty article_num, got %v", detail["article_num"])
	}
	if detail["source"] != "manual" {
		t.Fatalf("expected source=manual, got %v", detail["source"])
	}
	if detail["is_placeholder"] != true {
		t.Fatalf("expected is_placeholder=true, got %v", detail["is_placeholder"])
	}

	c.DoJSON(
		t,
		http.MethodPatch,
		fmt.Sprintf("/api/product-brand-articles/%d", id),
		map[string]any{"article_num": articleNum},
		http.StatusOK,
	)

	detail = c.DoJSON(
		t,
		http.MethodGet,
		fmt.Sprintf("/api/product-brand-articles/%d", id),
		nil,
		http.StatusOK,
	)
	if detail["article_num"] != articleNum {
		t.Fatalf("expected article_num=%q, got %v", articleNum, detail["article_num"])
	}
	if detail["source"] != "manual" {
		t.Fatalf("expected source=manual after update, got %v", detail["source"])
	}
	if detail["is_placeholder"] != false {
		t.Fatalf("expected is_placeholder=false, got %v", detail["is_placeholder"])
	}
}
