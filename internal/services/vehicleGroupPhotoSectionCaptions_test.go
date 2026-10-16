package services

import (
	"encoding/json"
	"reflect"
	"strings"
	"testing"

	"github.com/dronm/steklomarket/internal/models"
)

func TestCatalogTextOrderNormalizesNewAndLegacyRequests(t *testing.T) {
	for _, texts := range [][]string{
		{"Toyota Camry XV70", "2017-24", "(Тойота Камри)"},
		{"лобовое стекло", "Toyota Camry XV70", "2017-24", "(Тойота Камри)", "Опции"},
	} {
		original := append([]string(nil), texts...)
		input := VehicleGroupEditablePhotoInput{Slot: "catalog", Texts: texts}
		normalizeEditablePhotoTexts(&input)
		want := []string{"Toyota Camry XV70", "2017-24", "(Тойота Камри)", "", ""}
		if !reflect.DeepEqual(input.Texts, want) {
			t.Fatalf("catalogue text order = %v, want %v", input.Texts, want)
		}
		if !reflect.DeepEqual(texts, original) {
			t.Fatal("catalogue normalization mutated the caller's draft text slice")
		}
	}
}

func TestPhotoSectionContentUsesSlotSpecificRendering(t *testing.T) {
	for _, test := range []struct {
		slot       string
		mode       string
		texts      []string
		labels     []string
		components []EditablePhotoComponent
		wantTexts  []string
		wantLabels []string
	}{
		{slot: "main", mode: "main", texts: []string{"glass", "car", "years", "ru", "options"}, wantTexts: []string{"glass", "car", "years", "ru", "options"}},
		{slot: "catalog", mode: "catalog", texts: []string{"car", "years", "ru", "", ""}, wantTexts: []string{"car", "years", "ru"}},
		{slot: "options_external", mode: "options", labels: []string{"ОКНА В ШЁЛКЕ ПОД ОПЦИИ", "Камера: разъём"}, wantLabels: []string{"ОКНА В ШЁЛКЕ ПОД ОПЦИИ", "Камера: разъём"}},
		{slot: "options_inside", mode: "options", labels: []string{}, wantLabels: []string{}},
		{slot: "equipment_10", mode: "equipment", labels: []string{"ФУРНИТУРА / изменённая подпись"}, wantLabels: []string{"ФУРНИТУРА / изменённая подпись"}},
		{slot: "equipment_1", mode: "equipment"},
		{slot: "equipment_collage_2", mode: "equipment", components: []EditablePhotoComponent{{}, {}}},
		{slot: "customer", mode: "frame", texts: []string{"ignored"}},
		{slot: "glass_inside", mode: "frame"},
	} {
		t.Run(test.slot, func(t *testing.T) {
			mode, texts, labels := editablePhotoRenderContent(VehicleGroupEditablePhotoInput{Slot: test.slot, Texts: test.texts, Labels: test.labels, Components: test.components})
			if mode != test.mode || !reflect.DeepEqual(texts, test.wantTexts) || !reflect.DeepEqual(labels, test.wantLabels) {
				t.Fatalf("render content = %q, %v, %v", mode, texts, labels)
			}
		})
	}
}

func TestEditableCaptionsRetainWordingIndependentOfOptionIdentity(t *testing.T) {
	context := &models.VehicleGroupPhotoOptionContext{ProductCount: 1, Signature: "snapshot", EquipmentLabels: []string{"АНТЕННА"}}
	input := VehicleGroupEditablePhotoInput{
		Slot: "equipment_9", Labels: []string{"АНТЕННА — разъём слева", "Другая подпись"},
		Settings: json.RawMessage(`{"labels":["АНТЕННА — разъём слева","Другая подпись"]}`),
	}
	if err := savePhotoOptionDependency(&input, context); err != nil {
		t.Fatal(err)
	}
	var settings struct {
		Labels           []string                      `json:"labels"`
		EditableCaptions bool                          `json:"editable_captions"`
		Dependency       *models.PhotoOptionDependency `json:"option_dependency"`
	}
	if err := json.Unmarshal(input.Settings, &settings); err != nil {
		t.Fatal(err)
	}
	if !reflect.DeepEqual(settings.Labels, input.Labels) || !settings.EditableCaptions || settings.Dependency == nil || settings.Dependency.Mode != "all" {
		t.Fatalf("edited captions or their independent snapshot lost: %s", input.Settings)
	}
	if review, reasons := photoOptionReview(input.Slot, input.Settings, context); review || len(reasons) != 0 {
		t.Fatalf("custom text is mistaken for a missing catalogue option: %v", reasons)
	}
	context.Signature = "changed-options"
	if review, _ := photoOptionReview(input.Slot, input.Settings, context); !review {
		t.Fatal("edited captions must still be reviewed when their source options change")
	}
}

func TestEditablePhotoCaptionValidationBoundsUnicode(t *testing.T) {
	input := VehicleGroupEditablePhotoInput{GroupID: 1, GlassKind: "windshield", Slot: "options_external", Texts: []string{"", "", "", "", ""}, Labels: []string{strings.Repeat("Ё", 4000)}}
	if err := validateEditablePhotoProcessInput(input); err != nil {
		t.Fatalf("valid Unicode caption rejected: %v", err)
	}
	input.Labels[0] += "Ё"
	if err := validateEditablePhotoProcessInput(input); err == nil {
		t.Fatal("caption longer than 4000 Unicode characters accepted")
	}
	input.Labels = make([]string, 41)
	if err := validateEditablePhotoProcessInput(input); err == nil {
		t.Fatal("more than forty editable captions accepted")
	}
}
