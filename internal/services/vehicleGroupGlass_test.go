package services

import (
	"reflect"
	"testing"
)

func TestNormalizeVehicleGroupDistributionSelectionWholeGroup(t *testing.T) {
	t.Parallel()

	hierarchy := testVehicleGroupDistributionHierarchy()
	variants, bodies, err := normalizeVehicleGroupDistributionSelection(
		hierarchy,
		true,
		[]int{999},
		[]int{999},
	)
	if err != nil {
		t.Fatalf("normalize whole group selection: %v", err)
	}

	assertIntSliceEqual(t, variants, []int{10, 20, 30})
	assertIntSliceEqual(t, bodies, []int{101, 102, 201})
}

func TestNormalizeVehicleGroupDistributionSelectionExpandsVariantBodies(t *testing.T) {
	t.Parallel()

	hierarchy := testVehicleGroupDistributionHierarchy()
	variants, bodies, err := normalizeVehicleGroupDistributionSelection(
		hierarchy,
		false,
		[]int{10},
		nil,
	)
	if err != nil {
		t.Fatalf("normalize variant selection: %v", err)
	}

	assertIntSliceEqual(t, variants, []int{10})
	assertIntSliceEqual(t, bodies, []int{101, 102})
}

func TestNormalizeVehicleGroupDistributionSelectionCanonicalizesCompletedVariant(t *testing.T) {
	t.Parallel()

	hierarchy := testVehicleGroupDistributionHierarchy()
	variants, bodies, err := normalizeVehicleGroupDistributionSelection(
		hierarchy,
		false,
		nil,
		[]int{102, 101},
	)
	if err != nil {
		t.Fatalf("normalize completed variant selection: %v", err)
	}

	assertIntSliceEqual(t, variants, []int{10})
	assertIntSliceEqual(t, bodies, []int{101, 102})
}

func TestNormalizeVehicleGroupDistributionSelectionKeepsPartialVariant(t *testing.T) {
	t.Parallel()

	hierarchy := testVehicleGroupDistributionHierarchy()
	variants, bodies, err := normalizeVehicleGroupDistributionSelection(
		hierarchy,
		false,
		nil,
		[]int{101},
	)
	if err != nil {
		t.Fatalf("normalize partial variant selection: %v", err)
	}

	assertIntSliceEqual(t, variants, []int{})
	assertIntSliceEqual(t, bodies, []int{101})
}

func TestNormalizeVehicleGroupDistributionSelectionRejectsForeignIDs(t *testing.T) {
	t.Parallel()

	hierarchy := testVehicleGroupDistributionHierarchy()

	if _, _, err := normalizeVehicleGroupDistributionSelection(
		hierarchy,
		false,
		[]int{999},
		nil,
	); err == nil {
		t.Fatal("expected a foreign variant error")
	}

	if _, _, err := normalizeVehicleGroupDistributionSelection(
		hierarchy,
		false,
		nil,
		[]int{999},
	); err == nil {
		t.Fatal("expected a foreign body error")
	}
}

func TestUniquePositiveIDs(t *testing.T) {
	t.Parallel()

	values, err := uniquePositiveIDs([]int{3, 1, 3, 2}, "ids")
	if err != nil {
		t.Fatalf("unique positive ids: %v", err)
	}
	assertIntSliceEqual(t, values, []int{3, 1, 2})

	if _, err := uniquePositiveIDs([]int{1, 0}, "ids"); err == nil {
		t.Fatal("expected a non-positive identifier error")
	}
}

func testVehicleGroupDistributionHierarchy() vehicleGroupDistributionHierarchy {
	return vehicleGroupDistributionHierarchy{
		VariantIDs: map[int]struct{}{
			10: {},
			20: {},
			30: {},
		},
		BodyVariantIDs: map[int]int{
			101: 10,
			102: 10,
			201: 20,
		},
		VariantBodyIDs: map[int][]int{
			10: {101, 102},
			20: {201},
			30: {},
		},
	}
}

func assertIntSliceEqual(t *testing.T, actual, expected []int) {
	t.Helper()
	if !reflect.DeepEqual(actual, expected) {
		t.Fatalf("unexpected ids: got %v, want %v", actual, expected)
	}
}
