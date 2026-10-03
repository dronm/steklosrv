package services

import (
	"testing"
)

func TestCommonPhotoScopeAndSources(t *testing.T) {
	for _, test := range []struct {
		slot      string
		meaning   string
		automatic bool
	}{
		{slot: "options_external"},
		{slot: "glass_inside", meaning: "R", automatic: true},
		{slot: "options_inside", meaning: "O", automatic: true},
	} {
		meaning, common := commonPhotoMeaning(test.slot)
		if !common || meaning != test.meaning || editablePhotoMeaning(test.slot) != test.meaning {
			t.Fatalf("wrong AGC meaning for %s: %q", test.slot, meaning)
		}
		input := VehicleGroupEditablePhotoInput{GroupID: 7, Slot: test.slot, Texts: []string{"", "", "", "", ""}}
		if err := validateEditablePhotoProcessInput(input); err != nil {
			t.Fatal(err)
		}
		input.SourceItemID = 42
		if err := validateEditablePhotoProcessInput(input); (err == nil) != test.automatic {
			t.Fatalf("unexpected AGC source validation for %s: %v", test.slot, err)
		}
		input.SourceItemID, input.VehicleID = 0, 2
		if err := validateEditablePhotoProcessInput(input); err == nil {
			t.Fatal("group-level photo accepted a vehicle id")
		}
	}
	if editablePhotoMeaning("main") != "F" {
		t.Fatal("main photo no longer uses F")
	}
	if _, common := commonPhotoMeaning("catalog"); common {
		t.Fatal("existing vehicle slot became a common slot")
	}
}
