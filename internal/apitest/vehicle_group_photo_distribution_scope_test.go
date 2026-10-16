//go:build integration

package apitest

import (
	"encoding/json"
	"fmt"
	"net/http"
	"strings"
	"testing"

	"github.com/dronm/steklomarket/internal/models"
)

// Run against a migrated development API using API_BASE_URL/API_USER/API_PWD,
// following the same fixture and cleanup conventions as Glasses distribution.
func TestVehiclePhotoVariantsUseDistributedBodyScopes(t *testing.T) {
	c := NewClient(t)
	c.Login(t)
	windshieldKind := photoDistributionSeededKind(t, c, "windshield")
	rearKind := photoDistributionSeededKind(t, c, "rear_glass")
	prefix := vehicleGroupGlassTestEurocodePrefix(t)
	group := createVehicleGroupWithBase(t, c, "photo_distribution_scope")
	c.DoJSON(t, http.MethodPatch, fmt.Sprintf("/api/vehicle-groups/%d", group.ID), map[string]any{"eurocode": prefix}, http.StatusOK)
	baseBody := createVehicleGroupBodyForVariant(t, c, group.BaseVariantID, "photo_scope_unselected_base")

	region := createVehicleRegionCatalogueItem(t, c, "photo_scope_selected_region")
	selectedArticle := TestID("photo_scope_selected_variant")
	variant := c.DoJSON(t, http.MethodPost, "/api/vehicle-group-variants", map[string]any{
		"vehicle_group_id": group.ID,
		"article_num":      selectedArticle,
		"is_base":          false,
		"year_from":        2019,
		"year_to":          2021,
		"region_code":      region,
		"restyling_num":    1,
		"name_cache":       "Selected subgroup",
		"is_active":        true,
	}, http.StatusCreated)
	variantID := IntFromJSON(t, variant, "id")
	selectedBody := createVehicleGroupBodyForVariant(t, c, variantID, "photo_scope_selected_body")
	c.DoJSON(t, http.MethodPatch, fmt.Sprintf("/api/vehicle-group-bodies/%d", selectedBody), map[string]any{"year_from": 2019, "year_to": 2021}, http.StatusOK)

	analogue := createVehicleGroupWithBase(t, c, "photo_scope_unrelated_analogue")
	createVehicleGroupBodyForVariant(t, c, analogue.BaseVariantID, "photo_scope_analogue_body")
	c.DoJSON(t, http.MethodPost, "/api/vehicle-group-variants/merge", map[string]any{
		"target_article_num": selectedArticle,
		"other_article_num":  analogue.BaseVariantArticleNum,
	}, http.StatusOK)
	windshield := createProductWithEurocodeAndKind(t, c, "PHOTO_SCOPE_WINDSHIELD", prefix, windshieldKind)
	rear := createProductWithEurocodeAndKind(t, c, "PHOTO_SCOPE_REAR", prefix, rearKind)
	t.Cleanup(func() {
		deleteVehicleGroupProductBindings(t, c, group.ID)
		deleteVehicleGroupProductBindings(t, c, analogue.ID)
	})

	if state := photoDistributionState(t, c, group.ID, "windshield"); len(state.Vehicles) != 0 {
		t.Fatalf("catalogue bodies without distributed products produced photo subtabs: %+v", state.Vehicles)
	}
	distribute := func(product int, variantIDs, bodyIDs []int) {
		t.Helper()
		c.DoJSON(t, http.MethodPost, fmt.Sprintf("/api/vehicle-groups/%d/glasses/distribute", group.ID), map[string]any{
			"product_ids":               []int{product},
			"whole_group_selected":      false,
			"vehicle_group_variant_ids": variantIDs,
			"vehicle_group_body_ids":    bodyIDs,
		}, http.StatusCreated)
	}
	distribute(windshield, []int{variantID}, nil)
	first := photoDistributionState(t, c, group.ID, "windshield")
	if len(first.Vehicles) != 1 || first.Vehicles[0].SourceVehicleGroupID != group.ID || first.Vehicles[0].SourceVariantID != variantID || first.Vehicles[0].RegionCode != strings.ToUpper(region) {
		t.Fatalf("one selected subgroup should produce only its owner-local vehicle type: %+v", first.Vehicles)
	}
	if first.Vehicles[0].YearFrom != 2019 || first.Vehicles[0].YearTo == nil || *first.Vehicles[0].YearTo != 2021 {
		t.Fatalf("unselected bodies changed the selected body's years: %+v", first.Vehicles[0])
	}
	stableID := first.Vehicles[0].ID
	if state := photoDistributionState(t, c, group.ID, "rear_glass"); len(state.Vehicles) != 0 {
		t.Fatalf("windshield distribution leaked into rear-glass subtabs: %+v", state.Vehicles)
	}

	// A later body does not extend an already materialized subgroup selection.
	laterBody := createVehicleGroupBodyForVariant(t, c, variantID, "photo_scope_later_body")
	c.DoJSON(t, http.MethodPatch, fmt.Sprintf("/api/vehicle-group-bodies/%d", laterBody), map[string]any{"year_from": 2010, "year_to": 2030}, http.StatusOK)
	unchanged := photoDistributionState(t, c, group.ID, "windshield")
	if len(unchanged.Vehicles) != 1 || unchanged.Vehicles[0].ID != stableID || unchanged.Vehicles[0].YearFrom != 2019 || unchanged.Vehicles[0].YearTo == nil || *unchanged.Vehicles[0].YearTo != 2021 {
		t.Fatalf("new undistributed body expanded the existing snapshot: %+v", unchanged.Vehicles)
	}

	// Body-only rear distribution must ignore the other subgroup and glass kind.
	distribute(rear, nil, []int{baseBody})
	rearState := photoDistributionState(t, c, group.ID, "rear_glass")
	if len(rearState.Vehicles) != 1 || rearState.Vehicles[0].SourceVariantID != group.BaseVariantID || rearState.Vehicles[0].YearFrom != 2020 {
		t.Fatalf("body-only rear scope expanded unrelated vehicles: %+v", rearState.Vehicles)
	}
	if state := photoDistributionState(t, c, group.ID, "windshield"); len(state.Vehicles) != 1 || state.Vehicles[0].ID != stableID {
		t.Fatalf("rear-glass distribution changed windshield scope: %+v", state.Vehicles)
	}

	deleteVehicleGroupProductBindings(t, c, group.ID)
	empty := photoDistributionState(t, c, group.ID, "windshield")
	if len(empty.Vehicles) != 0 || len(empty.ArchivedVehicles) != 1 || empty.ArchivedVehicles[0].ID != stableID {
		t.Fatalf("removing the last distribution should archive its variant: %+v", empty)
	}
	// A new command intentionally takes a fresh body snapshot and restores the
	// same logical variant rather than creating a second photo owner.
	distribute(windshield, []int{variantID}, nil)
	restored := photoDistributionState(t, c, group.ID, "windshield")
	if len(restored.Vehicles) != 1 || restored.Vehicles[0].ID != stableID || restored.Vehicles[0].YearFrom != 2010 || restored.Vehicles[0].YearTo == nil || *restored.Vehicles[0].YearTo != 2030 {
		t.Fatalf("redistribution failed to restore identity with fresh covered years: %+v", restored.Vehicles)
	}
	c.DoJSON(t, http.MethodPatch, fmt.Sprintf("/api/products/%d", windshield), map[string]any{"product_kind_id": rearKind}, http.StatusOK)
	if state := photoDistributionState(t, c, group.ID, "windshield"); len(state.Vehicles) != 0 {
		t.Fatalf("changing the distributed product's kind left a stale windshield variant: %+v", state.Vehicles)
	}
	if state := photoDistributionState(t, c, group.ID, "rear_glass"); len(state.Vehicles) != 1 || state.Vehicles[0].SourceVariantID != variantID {
		t.Fatalf("changed product kind did not move live applicability to rear glass: %+v", state.Vehicles)
	}
}

func photoDistributionSeededKind(t *testing.T, c *Client, code string) int {
	t.Helper()
	for _, row := range seededCardConfigurationRows(t, c, "/api/product-kinds", map[string]any{"code": map[string]any{"o": "e", "v": code}}) {
		if row["code"] == code {
			return IntFromJSON(t, row, "id")
		}
	}
	t.Fatalf("seeded product kind %q is required", code)
	return 0
}

func photoDistributionState(t *testing.T, c *Client, groupID int, kind string) models.VehicleGroupVehiclePhotos {
	t.Helper()
	response := c.DoJSON(t, http.MethodGet, fmt.Sprintf("/api/vehicle-groups/%d/photos/vehicles?glass_kind=%s", groupID, kind), nil, http.StatusOK)
	data, err := json.Marshal(response)
	if err != nil {
		t.Fatal(err)
	}
	var state models.VehicleGroupVehiclePhotos
	if err := json.Unmarshal(data, &state); err != nil {
		t.Fatal(err)
	}
	return state
}

func TestVehiclePhotoVariantsIncludeSelectedBodylessSubgroup(t *testing.T) {
	c := NewClient(t)
	c.Login(t)
	group := createVehicleGroupWithBase(t, c, "photo_bodyless_subgroup")
	prefix := vehicleGroupGlassTestEurocodePrefix(t)
	c.DoJSON(t, http.MethodPatch, fmt.Sprintf("/api/vehicle-groups/%d", group.ID), map[string]any{"eurocode": prefix}, http.StatusOK)
	product := createProductWithEurocodeAndKind(t, c, "PHOTO_BODYLESS_WINDSHIELD", prefix, photoDistributionSeededKind(t, c, "windshield"))
	t.Cleanup(func() { deleteVehicleGroupProductBindings(t, c, group.ID) })

	distribute := func() {
		t.Helper()
		c.DoJSON(t, http.MethodPost, fmt.Sprintf("/api/vehicle-groups/%d/glasses/distribute", group.ID), map[string]any{
			"product_ids":               []int{product},
			"whole_group_selected":      false,
			"vehicle_group_variant_ids": []int{group.BaseVariantID},
			"vehicle_group_body_ids":    []int{},
		}, http.StatusCreated)
	}
	distribute()
	state := photoDistributionState(t, c, group.ID, "windshield")
	if len(state.Vehicles) != 1 || state.Vehicles[0].SourceVariantID != group.BaseVariantID || state.Vehicles[0].YearFrom != 2006 || state.Vehicles[0].YearTo == nil || *state.Vehicles[0].YearTo != 2013 {
		t.Fatalf("selected bodyless subgroup should produce a vehicle with subgroup years: %+v", state.Vehicles)
	}
	stableID := state.Vehicles[0].ID
	if other := photoDistributionState(t, c, group.ID, "rear_glass"); len(other.Vehicles) != 0 {
		t.Fatalf("bodyless windshield selection leaked into another glass kind: %+v", other.Vehicles)
	}

	// Catalogue bodies added later remain outside the existing distribution.
	createVehicleGroupBodyForVariant(t, c, group.BaseVariantID, "photo_bodyless_later_body")
	later := photoDistributionState(t, c, group.ID, "windshield")
	if len(later.Vehicles) != 1 || later.Vehicles[0].ID != stableID || later.Vehicles[0].YearFrom != 2006 || later.Vehicles[0].YearTo == nil || *later.Vehicles[0].YearTo != 2013 {
		t.Fatalf("new unselected body replaced the subgroup-year fallback: %+v", later.Vehicles)
	}
	deleteVehicleGroupProductBindings(t, c, group.ID)
	if empty := photoDistributionState(t, c, group.ID, "windshield"); len(empty.Vehicles) != 0 {
		t.Fatalf("removing all live targets left a bodyless vehicle active: %+v", empty.Vehicles)
	}
	distribute()
	covered := photoDistributionState(t, c, group.ID, "windshield")
	if len(covered.Vehicles) != 1 || covered.Vehicles[0].ID != stableID || covered.Vehicles[0].YearFrom != 2020 || covered.Vehicles[0].YearTo == nil || *covered.Vehicles[0].YearTo != 2025 {
		t.Fatalf("covered body years should replace fallback without changing the photo owner: %+v", covered.Vehicles)
	}
}
