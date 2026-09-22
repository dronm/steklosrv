//go:build integration

package apitest

import (
	"fmt"
	"net/http"
	"net/url"
	"strings"
	"testing"
)

func TestProductOfferCreatedAndRegeneratedByDistributionWorkflow(t *testing.T) {
	c := NewClient(t)
	c.Login(t)

	eurocodePrefix := vehicleGroupGlassTestEurocodePrefix(t)
	group := createVehicleGroupWithBase(t, c, "product_offer_distribution_group")
	c.DoJSON(t, http.MethodPatch, fmt.Sprintf("/api/vehicle-groups/%d", group.ID), map[string]any{
		"eurocode": eurocodePrefix,
	}, http.StatusOK)

	productPrefix := "PRODUCT_OFFER_DISTRIBUTION_PRODUCT"
	productKindID := createProductKind(t, c, "PRODUCT_OFFER_DISTRIBUTION_KIND")
	productID := createProductWithEurocodeAndKind(
		t,
		c,
		productPrefix,
		eurocodePrefix,
		productKindID,
	)
	t.Cleanup(func() {
		deleteVehicleGroupProductBindings(t, c, group.ID)
	})

	c.DoJSON(
		t,
		http.MethodPost,
		fmt.Sprintf("/api/vehicle-groups/%d/glasses/distribute", group.ID),
		map[string]any{
			"product_ids":               []int{productID},
			"whole_group_selected":      false,
			"vehicle_group_variant_ids": []int{group.BaseVariantID},
			"vehicle_group_body_ids":    []int{},
		},
		http.StatusCreated,
	)

	offer := requireProductOffer(t, c, productID, group.ID)
	wantSellerArticle := group.ArticleNum + "-" + TestID(productPrefix+"_ARTICLE")
	if got := StringFromJSON(t, offer, "seller_article_num"); got != wantSellerArticle {
		t.Fatalf("unexpected seller article: got %q, want %q", got, wantSellerArticle)
	}
	productDescription := TestID(productPrefix)
	if title := StringFromJSON(t, offer, "title"); !strings.Contains(title, productDescription) {
		t.Fatalf("expected generated title to contain %q, got %q", productDescription, title)
	}
	if description := StringFromJSON(t, offer, "description"); !strings.Contains(description, productDescription) {
		t.Fatalf("expected generated description to contain %q, got %q", productDescription, description)
	}

	condition := TestID("product_offer_condition")
	differences := TestID("product_offer_differences")
	features := TestID("product_offer_features")
	c.DoJSON(
		t,
		http.MethodPatch,
		fmt.Sprintf(
			"/api/vehicle-groups/%d/glasses/variants/%d/summary-annotations",
			group.ID,
			group.BaseVariantID,
		),
		map[string]any{
			"items": []map[string]any{
				{
					"column_code": "wiper_heat",
					"condition":   condition,
					"differences": differences,
					"features":    features,
				},
			},
		},
		http.StatusOK,
	)

	offer = requireProductOffer(t, c, productID, group.ID)
	description := StringFromJSON(t, offer, "description")
	for _, expected := range []string{condition, differences, features} {
		if !strings.Contains(description, expected) {
			t.Fatalf("expected regenerated description to contain %q, got %q", expected, description)
		}
	}
}

func TestProductOfferWaitsForVehicleGroupActivation(t *testing.T) {
	c := NewClient(t)
	c.Login(t)

	eurocodePrefix := vehicleGroupGlassTestEurocodePrefix(t)
	group := createVehicleGroupWithBase(t, c, "product_offer_inactive_group")
	c.DoJSON(t, http.MethodPatch, fmt.Sprintf("/api/vehicle-groups/%d", group.ID), map[string]any{
		"eurocode":  eurocodePrefix,
		"is_active": false,
	}, http.StatusOK)

	productKindID := createProductKind(t, c, "PRODUCT_OFFER_INACTIVE_KIND")
	productID := createProductWithEurocodeAndKind(
		t,
		c,
		"PRODUCT_OFFER_INACTIVE_PRODUCT",
		eurocodePrefix,
		productKindID,
	)
	t.Cleanup(func() {
		deleteVehicleGroupProductBindings(t, c, group.ID)
	})

	c.DoJSON(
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

	if offers := productOffers(t, c, productID, group.ID); len(offers) != 0 {
		t.Fatalf("expected no offer for an inactive vehicle group, got %#v", offers)
	}

	c.DoJSON(t, http.MethodPatch, fmt.Sprintf("/api/vehicle-groups/%d", group.ID), map[string]any{
		"is_active": true,
	}, http.StatusOK)

	requireProductOffer(t, c, productID, group.ID)
}

func TestProductOfferBindingPropagatesToAnalogueGroup(t *testing.T) {
	c := NewClient(t)
	c.Login(t)

	eurocodePrefix := vehicleGroupGlassTestEurocodePrefix(t)
	sourceGroup := createVehicleGroupWithBase(t, c, "product_offer_analogue_source")
	targetGroup := createVehicleGroupWithBase(t, c, "product_offer_analogue_target")
	c.DoJSON(t, http.MethodPatch, fmt.Sprintf("/api/vehicle-groups/%d", sourceGroup.ID), map[string]any{
		"eurocode": eurocodePrefix,
	}, http.StatusOK)
	c.DoJSON(t, http.MethodPatch, fmt.Sprintf("/api/vehicle-groups/%d", targetGroup.ID), map[string]any{
		"is_active": false,
	}, http.StatusOK)

	variantIDA := min(sourceGroup.BaseVariantID, targetGroup.BaseVariantID)
	variantIDB := max(sourceGroup.BaseVariantID, targetGroup.BaseVariantID)
	c.DoJSON(t, http.MethodPost, "/api/vehicle-group-variant-twins", map[string]any{
		"variant_id_a": variantIDA,
		"variant_id_b": variantIDB,
	}, http.StatusCreated)

	productKindID := createProductKind(t, c, "PRODUCT_OFFER_ANALOGUE_KIND")
	productID := createProductWithEurocodeAndKind(
		t,
		c,
		"PRODUCT_OFFER_ANALOGUE_PRODUCT",
		eurocodePrefix,
		productKindID,
	)
	t.Cleanup(func() {
		deleteVehicleGroupProductBindings(t, c, sourceGroup.ID)
		deleteVehicleGroupProductBindings(t, c, targetGroup.ID)
	})

	c.DoJSON(
		t,
		http.MethodPost,
		fmt.Sprintf("/api/vehicle-groups/%d/glasses/distribute", sourceGroup.ID),
		map[string]any{
			"product_ids":               []int{productID},
			"whole_group_selected":      false,
			"vehicle_group_variant_ids": []int{sourceGroup.BaseVariantID},
			"vehicle_group_body_ids":    []int{},
		},
		http.StatusCreated,
	)

	sourceOffer := requireProductOffer(t, c, productID, sourceGroup.ID)
	if got := IntFromJSON(t, sourceOffer, "product_id"); got != productID {
		t.Fatalf("unexpected source offer pricing-group product: got %d, want %d", got, productID)
	}
	if offers := productOffers(t, c, productID, targetGroup.ID); len(offers) != 0 {
		t.Fatalf("expected inactive analogue group to keep its binding without an offer, got %#v", offers)
	}

	c.DoJSON(t, http.MethodPatch, fmt.Sprintf("/api/vehicle-groups/%d", targetGroup.ID), map[string]any{
		"is_active": true,
	}, http.StatusOK)

	targetOffer := requireProductOffer(t, c, productID, targetGroup.ID)
	if got := IntFromJSON(t, targetOffer, "product_id"); got != productID {
		t.Fatalf("unexpected analogue offer pricing-group product: got %d, want %d", got, productID)
	}
	wantSellerArticle := targetGroup.ArticleNum + "-" + TestID("PRODUCT_OFFER_ANALOGUE_PRODUCT_ARTICLE")
	if got := StringFromJSON(t, targetOffer, "seller_article_num"); got != wantSellerArticle {
		t.Fatalf("unexpected analogue seller article: got %q, want %q", got, wantSellerArticle)
	}
}

func requireProductOffer(
	t *testing.T,
	c *Client,
	productID int,
	vehicleGroupID int,
) map[string]any {
	t.Helper()

	offers := productOffers(t, c, productID, vehicleGroupID)
	if len(offers) != 1 {
		t.Fatalf(
			"expected one offer for product %d and vehicle group %d, got %#v",
			productID,
			vehicleGroupID,
			offers,
		)
	}

	return offers[0]
}

func productOffers(
	t *testing.T,
	c *Client,
	productID int,
	vehicleGroupID int,
) []map[string]any {
	t.Helper()

	params := mustCollectionParamsJSON(t, map[string]any{
		"from":  0,
		"count": 10,
		"filter": []any{
			map[string]any{
				"f": map[string]any{
					"product_id": map[string]any{
						"o": "e",
						"v": productID,
					},
					"vehicle_group_id": map[string]any{
						"o": "e",
						"v": vehicleGroupID,
					},
				},
			},
		},
	})
	response := c.DoJSON(
		t,
		http.MethodGet,
		"/api/product-offers?params="+url.QueryEscape(params),
		nil,
		http.StatusOK,
	)
	rawRows, ok := response["rows"].([]any)
	if !ok {
		t.Fatalf("expected product offer rows, got %T", response["rows"])
	}

	rows := make([]map[string]any, 0, len(rawRows))
	for _, rawRow := range rawRows {
		row, ok := rawRow.(map[string]any)
		if !ok {
			t.Fatalf("expected product offer row object, got %T", rawRow)
		}
		rows = append(rows, row)
	}

	return rows
}
