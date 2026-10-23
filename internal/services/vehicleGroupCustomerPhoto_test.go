package services

import "testing"

func TestCustomerPhotoProcessingNeedsNoText(t *testing.T) {
	for _, texts := range [][]string{nil, {}, {"old type", "old car", "old years", "old name", "old options"}} {
		for _, logo := range []bool{false, true} {
			input := VehicleGroupEditablePhotoInput{GroupID: 1, GlassKind: "windshield", VehicleID: 2, Slot: "customer", Texts: texts, Logo: logo}
			if err := validateEditablePhotoProcessInput(input); err != nil {
				t.Fatalf("customer texts=%v logo=%v: %v", texts, logo, err)
			}
			normalizeEditablePhotoTexts(&input)
			if len(input.Texts) != 5 {
				t.Fatalf("customer storage shape has %d fields", len(input.Texts))
			}
			for _, text := range input.Texts {
				if text != "" {
					t.Fatal("customer photo retained an unused caption")
				}
			}
			mode, renderedTexts, labels := editablePhotoRenderContent(input)
			if mode != "frame" || len(renderedTexts) != 0 || len(labels) != 0 || input.Logo != logo {
				t.Fatal("customer photo changed its logo-only processing")
			}
		}
	}
}

func TestTextPhotoSlotsKeepTheirRequiredFields(t *testing.T) {
	for _, test := range []struct {
		slot  string
		texts []string
		valid bool
	}{
		{slot: "main"},
		{slot: "main", texts: []string{}},
		{slot: "main", texts: []string{"car", "years", "name"}},
		{slot: "main", texts: []string{"type", "car", "years", "name", "options"}, valid: true},
		{slot: "catalog"},
		{slot: "catalog", texts: []string{}},
		{slot: "catalog", texts: []string{"car", "years", "name"}, valid: true},
		{slot: "catalog", texts: []string{"type", "car", "years", "name", "options"}, valid: true},
	} {
		input := VehicleGroupEditablePhotoInput{GroupID: 1, GlassKind: "windshield", VehicleID: 2, Slot: test.slot, Texts: test.texts}
		if err := validateEditablePhotoProcessInput(input); (err == nil) != test.valid {
			t.Fatalf("%s texts=%v: valid=%v err=%v", test.slot, test.texts, test.valid, err)
		}
	}
}
