package httpapi

import (
	"bytes"
	"encoding/json"
	"io"
	"mime/multipart"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/dronm/steklomarket/internal/services"
)

func TestCommonPhotoScopeBinderAllowsPersistedKindFallback(t *testing.T) {
	for _, test := range []struct {
		kind  string
		valid bool
	}{
		{kind: "", valid: true},
		{kind: "windshield", valid: true},
		{kind: "rear_glass", valid: true},
		{kind: "side_glass", valid: true},
		{kind: "other", valid: true},
		{kind: "unsupported"},
	} {
		t.Run(test.kind, func(t *testing.T) {
			request := httptest.NewRequest("GET", "/?glass_kind="+test.kind, nil)
			request.SetPathValue("vehicleGroupID", "7")
			value, err := vehicleGroupCommonPhotoScopeBinder(request)
			if (err == nil) != test.valid {
				t.Fatalf("unexpected validation: %v", err)
			}
			if err == nil {
				input := value.(services.VehicleGroupPhotoScopeInput)
				if input.GroupID != 7 || input.GlassKind != test.kind {
					t.Fatalf("unexpected scope: %+v", input)
				}
			}
		})
	}
}

func TestCommonPhotoDeleteBinderRequiresExplicitGlassKind(t *testing.T) {
	for _, kind := range []string{"", "unsupported", "windshield", "rear_glass", "side_glass", "other"} {
		t.Run(kind, func(t *testing.T) {
			request := httptest.NewRequest("DELETE", "/?glass_kind="+kind, nil)
			request.SetPathValue("vehicleGroupID", "7")
			request.SetPathValue("slot", "glass_inside")
			value, err := vehicleGroupCommonPhotoBinder(false)(request)
			wantValid := kind != "" && kind != "unsupported"
			if (err == nil) != wantValid {
				t.Fatalf("unexpected validation: %v", err)
			}
			if err == nil {
				input := value.(services.VehicleGroupEditablePhotoInput)
				if input.GroupID != 7 || input.Slot != "glass_inside" || input.GlassKind != kind {
					t.Fatalf("unexpected delete scope: %+v", input)
				}
			}
		})
	}
}

func TestCommonPhotoProcessingRejectsMissingOrConflictingGlassKind(t *testing.T) {
	for _, test := range []struct {
		name      string
		slot      string
		formKind  string
		queryKind string
		valid     bool
	}{
		{name: "upload kind", slot: "glass_inside", formKind: "rear_glass", valid: true},
		{name: "upload query kind", slot: "glass_inside", queryKind: "rear_glass", valid: true},
		{name: "upload matching kind", slot: "glass_inside", formKind: "rear_glass", queryKind: "rear_glass", valid: true},
		{name: "upload missing kind", slot: "glass_inside"},
		{name: "upload invalid kind", slot: "glass_inside", formKind: "unsupported"},
		{name: "upload conflicting kind", slot: "glass_inside", formKind: "rear_glass", queryKind: "windshield"},
		{name: "collage kind", slot: "equipment_collage_1", formKind: "side_glass", valid: true},
		{name: "collage query kind", slot: "equipment_collage_1", queryKind: "side_glass", valid: true},
		{name: "collage missing kind", slot: "equipment_collage_1"},
		{name: "collage invalid kind", slot: "equipment_collage_1", formKind: "unsupported"},
		{name: "collage conflicting kind", slot: "equipment_collage_1", formKind: "rear_glass", queryKind: "windshield"},
	} {
		t.Run(test.name, func(t *testing.T) {
			var body bytes.Buffer
			writer := multipart.NewWriter(&body)
			if test.formKind != "" {
				writer.WriteField("glass_kind", test.formKind)
			}
			writer.WriteField("logo", "false")
			writer.WriteField("sources", "[42]")
			writer.WriteField("source_item_id", "42")
			writer.Close()
			request := httptest.NewRequest("POST", "/?glass_kind="+test.queryKind, &body)
			request.Header.Set("Content-Type", writer.FormDataContentType())
			request.SetPathValue("vehicleGroupID", "7")
			request.SetPathValue("slot", test.slot)
			value, err := vehicleGroupCommonPhotoBinder(true)(request)
			if (err == nil) != test.valid {
				t.Fatalf("unexpected validation: %v", err)
			}
			if err == nil {
				input := value.(services.VehicleGroupEditablePhotoInput)
				wantKind := test.formKind
				if wantKind == "" {
					wantKind = test.queryKind
				}
				if input.GlassKind != wantKind {
					t.Fatalf("lost processing scope: %+v", input)
				}
				for _, component := range input.Components {
					if closer, ok := component.Upload.Reader.(io.Closer); ok {
						closer.Close()
					}
				}
			}
		})
	}
}

func TestCommonPhotoEditableLabelFields(t *testing.T) {
	for _, slot := range []string{"options_external", "options_inside", "equipment_1", "equipment_9", "equipment_10"} {
		t.Run(slot, func(t *testing.T) {
			var body bytes.Buffer
			writer := multipart.NewWriter(&body)
			writer.WriteField("glass_kind", "windshield")
			writer.WriteField("labels", `["ОКНА В ШЁЛКЕ ПОД ОПЦИИ","Пользовательская строка","МОЛДИНГ","МОЛДИНГ"]`)
			writer.WriteField("logo", "true")
			writer.WriteField("option_signature", strings.Repeat("e", 64))
			writer.Close()
			request := httptest.NewRequest("POST", "/", &body)
			request.Header.Set("Content-Type", writer.FormDataContentType())
			request.SetPathValue("vehicleGroupID", "7")
			request.SetPathValue("slot", slot)
			value, err := vehicleGroupCommonPhotoBinder(true)(request)
			if err != nil {
				t.Fatal(err)
			}
			input := value.(services.VehicleGroupEditablePhotoInput)
			if input.Slot != slot || len(input.Labels) != 4 || input.Labels[1] != "Пользовательская строка" || input.Labels[2] != input.Labels[3] || !input.Logo || input.OptionSignature != strings.Repeat("e", 64) {
				t.Fatalf("lost editable labels or processing context: %+v", input)
			}
		})
	}
}

func TestCommonPhotoLabelLimitsAndJSONShape(t *testing.T) {
	forty := make([]string, 40)
	for index := range forty {
		forty[index] = "МОЛДИНГ"
	}
	fortyJSON, _ := json.Marshal(forty)
	fortyOneJSON, _ := json.Marshal(append(forty, "ФУРНИТУРА"))
	unicode4000, _ := json.Marshal([]string{strings.Repeat("Ё", 4000)})
	unicode4001, _ := json.Marshal([]string{strings.Repeat("Ё", 4001)})
	for _, test := range []struct {
		name   string
		labels string
		count  int
		valid  bool
	}{
		{name: "empty array", labels: `[]`, valid: true},
		{name: "forty lines", labels: string(fortyJSON), count: 40, valid: true},
		{name: "forty one lines", labels: string(fortyOneJSON)},
		{name: "four thousand unicode characters", labels: string(unicode4000), count: 1, valid: true},
		{name: "four thousand one unicode characters", labels: string(unicode4001)},
		{name: "null", labels: `null`},
		{name: "object", labels: `{}`},
		{name: "string", labels: `"АНТЕННА"`},
		{name: "null line", labels: `["АНТЕННА",null]`},
		{name: "number line", labels: `[42]`},
		{name: "malformed", labels: `[`},
		{name: "explicit blank", labels: ""},
	} {
		t.Run(test.name, func(t *testing.T) {
			var body bytes.Buffer
			writer := multipart.NewWriter(&body)
			writer.WriteField("glass_kind", "windshield")
			writer.WriteField("labels", test.labels)
			writer.Close()
			request := httptest.NewRequest("POST", "/", &body)
			request.Header.Set("Content-Type", writer.FormDataContentType())
			request.SetPathValue("vehicleGroupID", "7")
			request.SetPathValue("slot", "options_external")
			value, err := vehicleGroupCommonPhotoBinder(true)(request)
			if (err == nil) != test.valid {
				t.Fatalf("unexpected label validation: %v", err)
			}
			if test.valid && len(value.(services.VehicleGroupEditablePhotoInput).Labels) != test.count {
				t.Fatal("label array was truncated")
			}
		})
	}
}

func TestCommonPhotoEquipmentSlotLimit(t *testing.T) {
	for _, slot := range []string{"equipment_9", "equipment_10", "equipment_11"} {
		for _, process := range []bool{false, true} {
			var body bytes.Buffer
			writer := multipart.NewWriter(&body)
			writer.WriteField("glass_kind", "windshield")
			writer.Close()
			request := httptest.NewRequest("POST", "/?glass_kind=windshield", &body)
			request.Header.Set("Content-Type", writer.FormDataContentType())
			request.SetPathValue("vehicleGroupID", "7")
			request.SetPathValue("slot", slot)
			value, err := vehicleGroupCommonPhotoBinder(process)(request)
			if (err == nil) != (slot != "equipment_11") {
				t.Fatalf("slot=%s process=%v unexpected validation: %v", slot, process, err)
			}
			if err == nil && value.(services.VehicleGroupEditablePhotoInput).Slot != slot {
				t.Fatalf("wrong equipment slot: %+v", value)
			}
		}
	}
}
