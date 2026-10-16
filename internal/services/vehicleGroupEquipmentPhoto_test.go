package services

import (
	"encoding/json"
	"reflect"
	"testing"

	"github.com/dronm/steklomarket/internal/models"
)

func TestPhotoOptionContextRejectsEmptyAndStaleProcessing(t *testing.T) {
	optionContext := &models.VehicleGroupPhotoOptionContext{ProductCount: 2, Signature: "current"}
	for _, test := range []struct {
		name      string
		signature string
		context   *models.VehicleGroupPhotoOptionContext
		valid     bool
	}{
		{name: "current selection", signature: "current", context: optionContext, valid: true},
		{name: "legacy client", context: optionContext, valid: true},
		{name: "stale selection", signature: "previous", context: optionContext},
		{name: "no distribution", context: &models.VehicleGroupPhotoOptionContext{Signature: "empty"}},
		{name: "missing context"},
	} {
		t.Run(test.name, func(t *testing.T) {
			input := VehicleGroupEditablePhotoInput{OptionSignature: test.signature}
			err := validatePhotoOptionContext(&input, test.context)
			if (err == nil) != test.valid {
				t.Fatalf("processing validity: %v", err)
			}
			if test.valid && input.OptionContextSignature != optionContext.Signature {
				t.Fatal("server context was not captured for publication recheck")
			}
		})
	}
}

func TestPhotoOptionDependencyPreservesBankSettingsAndReviewsRemovedProfile(t *testing.T) {
	selection := models.VehicleGroupBrandPhotoSelection{ProductBrandID: 3, PhotoColor: models.PhotoColorGreen, HasHUD: true}
	optionContext := &models.VehicleGroupPhotoOptionContext{
		ProductCount: 1, Signature: "unchanged-options",
		BrandProfiles: []models.VehicleGroupPhotoBrandProfile{{Selection: selection}},
	}
	input := VehicleGroupEditablePhotoInput{
		Slot: "brand_properties", BrandSelection: &selection,
		Settings: json.RawMessage(`{"brand_photo_id":42,"logo":true}`),
	}
	if err := savePhotoOptionDependency(&input, optionContext); err != nil {
		t.Fatal(err)
	}
	var settings struct {
		BankID     int                           `json:"brand_photo_id"`
		Logo       bool                          `json:"logo"`
		Dependency *models.PhotoOptionDependency `json:"option_dependency"`
	}
	if err := json.Unmarshal(input.Settings, &settings); err != nil {
		t.Fatal(err)
	}
	if settings.BankID != 42 || !settings.Logo || settings.Dependency == nil || settings.Dependency.Brand == nil || *settings.Dependency.Brand != selection {
		t.Fatalf("bank settings or profile lost: %s", input.Settings)
	}
	if needsReview, _ := photoOptionReview(input.Slot, input.Settings, optionContext); needsReview {
		t.Fatal("current brand profile needs review")
	}
	optionContext.BrandProfiles = nil
	if needsReview, _ := photoOptionReview(input.Slot, input.Settings, optionContext); !needsReview {
		t.Fatal("removed profile must need review even when the option signature is unchanged")
	}
}

func TestEquipmentLabelsRequirePresentFeatures(t *testing.T) {
	got := equipmentLabels(map[string]bool{"antenna": false, "gps_antenna": true, "camera_heat": true, "wiper_heat": false, "full_heat_film": true, "moulding": true, "additional_equipment": true})
	want := []string{"АНТЕННА", "ОБОГРЕВ КАМЕРЫ", "ПОЛНЫЙ ОБОГРЕВ", "МОЛДИНГ", "ФУРНИТУРА"}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("got %v; want %v", got, want)
	}
	if len(equipmentLabels(nil)) != 0 {
		t.Fatal("missing features must not produce equipment labels")
	}
}

func TestEquipmentSlotsAndSourceScope(t *testing.T) {
	for _, slot := range []string{"equipment_1", "equipment_8", "equipment_9", "equipment_10", "equipment_collage_1", "equipment_collage_2", "brand_properties"} {
		input := VehicleGroupEditablePhotoInput{GroupID: 7, GlassKind: "windshield", Slot: slot, Texts: []string{"", "", "", "", ""}}
		if err := validateEditablePhotoProcessInput(input); err != nil {
			t.Fatal(err)
		}
		input.SourceItemID = 42
		wantAGC := equipmentPhotoSlot(slot)
		if err := validateEditablePhotoProcessInput(input); (err == nil) != wantAGC {
			t.Fatalf("slot %s source validation: %v", slot, err)
		}
	}
	for _, slot := range []string{"equipment_0", "equipment_11", "equipment_collage_3"} {
		if _, valid := commonPhotoMeaning(slot); valid {
			t.Fatalf("unexpected slot %s", slot)
		}
	}
}

func TestBrandPhotoColorFromProduct(t *testing.T) {
	for code, want := range map[string]models.PhotoColor{"CL": models.PhotoColorClear, "BL": models.PhotoColorBlue, "LG": models.PhotoColorGreen, "YA": models.PhotoColorGray, "ZS": models.PhotoColorBronze, "CK": models.PhotoColorAthermal} {
		if got := brandPhotoColor(code, false); got != want {
			t.Fatalf("%s: %s instead of %s", code, got, want)
		}
		if brandPhotoColor(code, true) != models.PhotoColorAthermal {
			t.Fatal("athermal property must take precedence")
		}
	}
}
