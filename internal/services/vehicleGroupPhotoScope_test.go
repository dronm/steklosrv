package services

import (
	"encoding/json"
	"reflect"
	"testing"

	"github.com/dronm/steklomarket/internal/models"
)

func TestVehiclePhotoDependencyRetainsOptionSettingsAndDetectsChangedApplicability(t *testing.T) {
	settings, err := photoVehicleSettings(json.RawMessage(`{"option_dependency":{"mode":"all","signature":"options"},"custom":"keep","glass_caption":"лобовое стекло"}`), "vehicle-before")
	if err != nil {
		t.Fatal(err)
	}
	var stored map[string]json.RawMessage
	if err := json.Unmarshal(settings, &stored); err != nil {
		t.Fatal(err)
	}
	if string(stored["custom"]) != `"keep"` || string(stored["option_dependency"]) != `{"mode":"all","signature":"options"}` {
		t.Fatalf("vehicle snapshot replaced existing option settings: %s", settings)
	}
	if reasons := photoVehicleReview("main", settings, "vehicle-before", "лобовое стекло"); len(reasons) != 0 {
		t.Fatalf("unchanged applicability needs review: %v", reasons)
	}
	if reasons := photoVehicleReview("main", settings, "vehicle-after", "лобовое стекло"); len(reasons) == 0 {
		t.Fatal("changed years/name or reused archived photo was not flagged")
	}
	if reasons := photoVehicleReview("catalog", settings, "vehicle-before", "лобовое стекло"); len(reasons) == 0 {
		t.Fatal("legacy catalogue photograph must be flagged for adding its vehicle captions")
	}
	if reasons := photoVehicleReview("customer", settings, "vehicle-after", "лобовое стекло"); len(reasons) != 0 {
		t.Fatal("customer photograph should not be flagged as rendered vehicle text")
	}
	catalog := json.RawMessage(`{"vehicle_signature":"vehicle-before","catalog_captions_rendered":true}`)
	if reasons := photoVehicleReview("catalog", catalog, "vehicle-before", "лобовое стекло"); len(reasons) != 0 {
		t.Fatalf("fresh catalogue captions incorrectly need review: %v", reasons)
	}
	if reasons := photoVehicleReview("catalog", catalog, "vehicle-after", "лобовое стекло"); len(reasons) == 0 {
		t.Fatal("changed catalogue years/name did not require review")
	}
	if _, err := photoVehicleSettings(json.RawMessage(`not-json`), "vehicle"); err == nil {
		t.Fatal("invalid saved settings were silently lost")
	}
}

func TestMainGlassCaptionReviewUsesCatalogueSnapshotWithoutChangingEditedText(t *testing.T) {
	settings := json.RawMessage(`{"vehicle_signature":"vehicle","glass_caption":"лобовое стекло","texts":["Мой текст"]}`)
	original := append([]byte(nil), settings...)
	if reasons := photoVehicleReview("main", settings, "vehicle", "лобовое стекло"); len(reasons) != 0 {
		t.Fatalf("edited visible wording must not replace the catalogue snapshot: %v", reasons)
	}
	if reasons := photoVehicleReview("main", settings, "vehicle", "ветровое стекло"); len(reasons) == 0 {
		t.Fatal("changed catalogue caption did not require review")
	}
	if !reflect.DeepEqual(settings, json.RawMessage(original)) {
		t.Fatal("caption review changed saved text or photo settings")
	}
	if reasons := photoVehicleReview("main", json.RawMessage(`{"vehicle_signature":"vehicle"}`), "vehicle", "лобовое стекло"); len(reasons) == 0 {
		t.Fatal("legacy main photo without a catalogue-caption snapshot did not require review")
	}
	if reasons := photoVehicleReview("main", json.RawMessage(`{"vehicle_signature":"vehicle","glass_caption":""}`), "vehicle", ""); len(reasons) != 0 {
		t.Fatal("explicit empty catalogue caption was mistaken for a missing snapshot")
	}
}

func TestPhotoOptionSignaturesSeparateGlassKinds(t *testing.T) {
	windshield := &models.VehicleGroupPhotoOptionContext{GlassKind: "windshield", ProductCount: 1}
	rear := *windshield
	rear.GlassKind = "rear_glass"
	if photoOptionContextSignature(windshield) == photoOptionContextSignature(&rear) {
		t.Fatal("identical features in different glass kinds share a dependency signature")
	}
	windshield.ProductCount = 2
	if photoOptionContextSignature(windshield) != photoOptionContextSignature(&models.VehicleGroupPhotoOptionContext{GlassKind: "windshield", ProductCount: 1}) {
		t.Fatal("adding a product with identical semantics should not invalidate photos")
	}
}

func TestFindPhotoVariantRequiresPersistedScopeMembership(t *testing.T) {
	vehicles := []models.VehicleGroupPhotoVehicle{{ID: 12, GlassKind: "rear_glass", YearFrom: 2017}}
	got, err := findPhotoVariant(vehicles, 12)
	if err != nil || !reflect.DeepEqual(*got, vehicles[0]) {
		t.Fatalf("selected scope membership lost: got=%+v err=%v", got, err)
	}
	if _, err := findPhotoVariant(vehicles, 13); err == nil {
		t.Fatal("vehicle from another or archived scope was accepted")
	}
}
