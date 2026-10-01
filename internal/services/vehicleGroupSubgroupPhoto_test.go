package services

import (
	"strings"
	"testing"
)

func TestSubgroupPhotoValidation(t *testing.T) {
	base := VehicleGroupSubgroupPhotoInput{GroupID: 1, VariantID: 2, Slot: "main", Texts: []string{"", "", "", "", ""}}
	if err := validateSubgroupPhotoInput(base); err != nil {
		t.Fatal(err)
	}
	for _, change := range []func(*VehicleGroupSubgroupPhotoInput){
		func(v *VehicleGroupSubgroupPhotoInput) { v.GroupID = 0 },
		func(v *VehicleGroupSubgroupPhotoInput) { v.VariantID = -1 },
		func(v *VehicleGroupSubgroupPhotoInput) { v.Slot = "comparison" },
		func(v *VehicleGroupSubgroupPhotoInput) { v.Slot = "customer"; v.SourceItemID = 12 },
		func(v *VehicleGroupSubgroupPhotoInput) { v.Texts = []string{"unexpected"} },
		func(v *VehicleGroupSubgroupPhotoInput) {
			v.Texts = []string{strings.Repeat("я", 4001), "", "", "", ""}
		},
	} {
		v := base
		change(&v)
		if err := validateSubgroupPhotoInput(v); err == nil {
			t.Fatalf("accepted invalid input: %+v", v)
		}
	}
}
