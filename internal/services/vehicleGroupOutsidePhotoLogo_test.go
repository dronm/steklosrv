package services

import (
	"encoding/json"
	"testing"

	"github.com/dronm/steklomarket/internal/models"
)

func TestOutsidePhotoRenderBoundaryUsesOnlyOptionalLogo(t *testing.T) {
	for _, logo := range []bool{false, true} {
		input := VehicleGroupEditablePhotoInput{
			Slot: "options_external", Logo: logo,
			Texts:  []string{"Ignored text", "Ignored vehicle", "Ignored year", "Ignored name", "Ignored options"},
			Labels: []string{"Ignored legacy caption"},
		}
		var template *editablePhotoTemplate
		templatePath := ""
		if code := predefinedPhotoTemplate(input.Slot, input.Logo); code != nil {
			if *code != "logo_template" {
				t.Fatalf("outside photo uses unexpected template %q", *code)
			}
			template = &editablePhotoTemplate{Code: *code}
			templatePath = "resolved-logo-template"
		}
		if got := editablePhotoNeedsRendering(input, template); got != logo {
			t.Fatalf("logo=%v: renderer required=%v; raw image must bypass composition", logo, got)
		}
		// This is the request builder used at the renderer.Render boundary.
		request := editablePhotoRenderRequest(input, "unchanged-source", templatePath)
		if request.Mode != "frame" || request.Texts != nil || request.Labels != nil || request.SourcePath != "unchanged-source" || request.TemplatePath != templatePath {
			t.Fatalf("outside render request contains caption data: %+v", request)
		}
		if editablePhotoCaptions(input.Slot) {
			t.Fatal("outside photos still opt into caption rendering")
		}
	}
}

func TestOutsidePhotoSettingsRemoveLegacyCaptionData(t *testing.T) {
	optionContext := &models.VehicleGroupPhotoOptionContext{ProductCount: 1, Signature: "current-options"}
	for _, logo := range []bool{false, true} {
		input := VehicleGroupEditablePhotoInput{
			Slot: "options_external", Logo: logo, Labels: []string{"Discarded caption"},
			Settings: json.RawMessage(`{"labels":["Old text"],"outside_caption_codes":["camera_count"],"editable_captions":true,"logo":true}`),
		}
		if err := savePhotoOptionDependency(&input, optionContext); err != nil {
			t.Fatal(err)
		}
		if input.Labels != nil {
			t.Fatalf("legacy request captions retained: %v", input.Labels)
		}
		var settings map[string]json.RawMessage
		if err := json.Unmarshal(input.Settings, &settings); err != nil {
			t.Fatal(err)
		}
		for _, field := range []string{"labels", "outside_caption_codes", "editable_captions"} {
			if _, exists := settings[field]; exists {
				t.Fatalf("legacy field %q retained in %s", field, input.Settings)
			}
		}
		if string(settings["rendering_mode"]) != `"logo_only"` {
			t.Fatalf("missing logo-only processing marker: %s", input.Settings)
		}
		var dependency models.PhotoOptionDependency
		if err := json.Unmarshal(settings["option_dependency"], &dependency); err != nil {
			t.Fatal(err)
		}
		if dependency.Mode != "all" || dependency.Signature != optionContext.Signature {
			t.Fatalf("outside photo no longer uses the ordinary option snapshot: %+v", dependency)
		}
		if review, reasons := photoOptionReview(input.Slot, input.Settings, optionContext); review {
			t.Fatalf("fresh logo-only photo requires review: %v", reasons)
		}
		_, _, labels := editablePhotoRenderContent(input)
		if labels != nil {
			t.Fatalf("caption data reached renderer after persistence: %v", labels)
		}
	}
}

func TestOutsidePhotoReviewFlagsOldTextRenderingAndKeepsOrdinarySnapshots(t *testing.T) {
	optionContext := &models.VehicleGroupPhotoOptionContext{ProductCount: 1, Signature: "current-options"}
	for _, settings := range []json.RawMessage{
		json.RawMessage(`{"labels":["Old edited caption"],"option_dependency":{"mode":"all","signature":"current-options"}}`),
		json.RawMessage(`{"labels":[],"outside_caption_codes":[],"option_dependency":{"mode":"all","signature":"current-options"}}`),
		json.RawMessage(`{"rendering_mode":"logo_only","labels":["Injected"],"option_dependency":{"mode":"all","signature":"current-options"}}`),
		json.RawMessage(`{"rendering_mode":"logo_only","editable_captions":true,"option_dependency":{"mode":"all","signature":"current-options"}}`),
	} {
		if review, _ := photoOptionReview("options_external", settings, optionContext); !review {
			t.Fatalf("legacy caption-rendered image accepted as logo-only: %s", settings)
		}
	}
	input := VehicleGroupEditablePhotoInput{Slot: "options_external", OptionSignature: optionContext.Signature}
	if err := validatePhotoOptionContext(&input, optionContext); err != nil || input.OptionContextSignature != optionContext.Signature {
		t.Fatalf("ordinary option signature rejected: %v", err)
	}
	input.OptionSignature = "previous-options"
	if err := validatePhotoOptionContext(&input, optionContext); err == nil {
		t.Fatal("stale supplied option signature accepted")
	}
	input.OptionSignature = ""
	if err := validatePhotoOptionContext(&input, optionContext); err != nil {
		t.Fatalf("server-derived option snapshot rejected: %v", err)
	}
	if err := savePhotoOptionDependency(&input, optionContext); err != nil {
		t.Fatal(err)
	}
	optionContext.Signature = "changed-options"
	if review, _ := photoOptionReview(input.Slot, input.Settings, optionContext); !review {
		t.Fatal("ordinary option changes no longer trigger review")
	}
}
