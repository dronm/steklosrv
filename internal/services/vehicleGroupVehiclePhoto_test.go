package services

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/dronm/steklomarket/pkg/photocompose"
)

func TestEditablePhotoValidation(t *testing.T) {
	base := VehicleGroupEditablePhotoInput{GroupID: 1, GlassKind: "windshield", VehicleID: 2, Slot: "main", Texts: []string{"", "", "", "", ""}}
	if err := validateEditablePhotoInput(base); err != nil {
		t.Fatal(err)
	}
	for _, change := range []func(*VehicleGroupEditablePhotoInput){
		func(v *VehicleGroupEditablePhotoInput) { v.GroupID = 0 },
		func(v *VehicleGroupEditablePhotoInput) { v.GlassKind = "" },
		func(v *VehicleGroupEditablePhotoInput) { v.GlassKind = "unknown" },
		func(v *VehicleGroupEditablePhotoInput) { v.VehicleID = -1 },
		func(v *VehicleGroupEditablePhotoInput) { v.Slot = "comparison" },
		func(v *VehicleGroupEditablePhotoInput) { v.Slot = "customer"; v.SourceItemID = 12 },
		func(v *VehicleGroupEditablePhotoInput) { value := "Invalid/code"; v.TemplateCode = &value },
		func(v *VehicleGroupEditablePhotoInput) { v.Texts = []string{"unexpected"} },
		func(v *VehicleGroupEditablePhotoInput) {
			v.Texts = []string{strings.Repeat("я", 4001), "", "", "", ""}
		},
	} {
		v := base
		change(&v)
		if err := validateEditablePhotoInput(v); err == nil {
			t.Fatalf("accepted invalid input: %+v", v)
		}
	}
}

func TestEditablePhotoTemplateContentType(t *testing.T) {
	for _, contentType := range []string{"image/png", "image/jpeg", "image/webp", "image/gif", "IMAGE/PNG", "image/png; charset=binary"} {
		if err := validateEditablePhotoTemplateContentType(contentType); err != nil {
			t.Fatalf("rejected supported template image %q: %v", contentType, err)
		}
	}
	for _, contentType := range []string{"", "application/pdf", "image/svg+xml", "application/octet-stream", "image/tiff", "image/png; bad"} {
		if err := validateEditablePhotoTemplateContentType(contentType); err == nil {
			t.Fatalf("accepted unsupported template %q", contentType)
		}
	}
}

func TestEditablePhotoProcessTemplateRequirement(t *testing.T) {
	base := VehicleGroupEditablePhotoInput{GroupID: 1, GlassKind: "windshield", VehicleID: 2, Slot: "main", Texts: []string{"", "", "", "", ""}}
	if err := validateEditablePhotoProcessInput(base); err != nil {
		t.Fatalf("main photo requires a client-selected template: %v", err)
	}
	// Main photo processing resolves the predefined template on the server.
	if err := validateEditablePhotoInput(VehicleGroupEditablePhotoInput{GroupID: 1, GlassKind: "windshield", VehicleID: 2, Slot: "main"}); err != nil {
		t.Fatalf("main photo delete requires a template: %v", err)
	}
	for _, slot := range []string{"catalog", "customer"} {
		input := base
		input.Slot = slot
		if err := validateEditablePhotoProcessInput(input); err != nil {
			t.Fatalf("%s must allow no decoration: %v", slot, err)
		}
	}
	code := "main_photo_blue"
	base.TemplateCode = &code
	if err := validateEditablePhotoProcessInput(base); err != nil {
		t.Fatalf("main photo with a template was rejected: %v", err)
	}
	base.Texts = nil
	if err := validateEditablePhotoProcessInput(base); err == nil {
		t.Fatal("process accepted missing text fields")
	}
}

func TestPredefinedPhotoTemplates(t *testing.T) {
	for _, slot := range []string{"main", "catalog", "customer", "options_external", "glass_inside", "options_inside", "packaging"} {
		for _, logo := range []bool{false, true} {
			code := predefinedPhotoTemplate(slot, logo)
			expected := ""
			if slot == "main" {
				expected = "main_template"
			} else if logo {
				expected = "logo_template"
			}
			if expected == "" {
				if code != nil {
					t.Fatalf("%s with logo disabled resolved a template", slot)
				}
			} else if code == nil || *code != expected {
				t.Fatalf("%s logo=%v resolved %v, expected %s", slot, logo, code, expected)
			}
		}
	}
}

func TestSnapshotEditablePhotoBoundsAndChecksums(t *testing.T) {
	for _, test := range []struct {
		name      string
		data      string
		limit     int64
		cancel    bool
		wantError bool
	}{
		{name: "normal", data: "photo input", limit: 100},
		{name: "empty", limit: 100, wantError: true},
		{name: "oversized", data: "too large", limit: 3, wantError: true},
		{name: "canceled", data: "photo input", limit: 100, cancel: true, wantError: true},
	} {
		t.Run(test.name, func(t *testing.T) {
			ctx, cancel := context.WithCancel(context.Background())
			defer cancel()
			if test.cancel {
				cancel()
			}
			filename := filepath.Join(t.TempDir(), "source")
			digest, err := snapshotPhotoInput(ctx, strings.NewReader(test.data), filename, test.limit)
			if (err != nil) != test.wantError {
				t.Fatalf("digest=%s err=%v", digest, err)
			}
			if !test.wantError {
				want := sha256.Sum256([]byte(test.data))
				if digest != hex.EncodeToString(want[:]) {
					t.Fatalf("digest=%s", digest)
				}
				data, err := os.ReadFile(filename)
				if err != nil || string(data) != test.data {
					t.Fatalf("data=%s err=%v", data, err)
				}
			}
		})
	}
}

func TestEditableRenderErrorsAreActionableRussian(t *testing.T) {
	for _, test := range []struct{ code, expected string }{
		{"TEMPLATE_OPAQUE", "прозрачную область"},
		{"MAIN_TEMPLATE_SIZE", "1200 × 1600"},
		{"SUBJECT_NOT_FOUND", "не найдено стекло"},
		{"SOURCE_TRANSPARENT", "полностью прозрачное"},
		{"TEXT_OVERFLOW", "Сократите текст"},
		{"INVALID_IMAGE", "исправное изображение"},
		{"RENDER_UNAVAILABLE", "Python, ImageMagick"},
	} {
		err := editablePhotoRenderError(&photocompose.RenderError{Code: test.code, Message: "internal secret /private/path --keep-background", Cause: errors.New("script failure")})
		if !strings.Contains(err.Error(), test.expected) || strings.Contains(err.Error(), "/private/path") || strings.Contains(err.Error(), "--keep-background") {
			t.Fatalf("code=%s error=%v", test.code, err)
		}
	}
}
