package httpapi

import (
	"bytes"
	"io"
	"mime/multipart"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/dronm/steklomarket/internal/services"
)

func TestEquipmentCollageMultipart(t *testing.T) {
	for _, test := range []struct {
		name, sources string
		upload        bool
		valid         bool
	}{
		{"mixed", `[42,0,43]`, true, true},
		{"missing upload", `[42,0]`, false, false},
		{"ambiguous upload", `[42,44]`, true, false},
		{"too many", `[1,2,3,4,5]`, false, false},
		{"empty", `[]`, false, false},
		{"negative", `[-1]`, false, false},
	} {
		t.Run(test.name, func(t *testing.T) {
			var body bytes.Buffer
			writer := multipart.NewWriter(&body)
			writer.WriteField("sources", test.sources)
			writer.WriteField("glass_kind", "windshield")
			writer.WriteField("logo", "true")
			writer.WriteField("option_signature", strings.Repeat("b", 64))
			if test.upload {
				part, _ := writer.CreateFormFile("file_1", "equipment.png")
				part.Write([]byte("fixture"))
			}
			writer.Close()
			request := httptest.NewRequest("POST", "/", &body)
			request.Header.Set("Content-Type", writer.FormDataContentType())
			request.SetPathValue("vehicleGroupID", "7")
			request.SetPathValue("slot", "equipment_collage_1")
			value, err := vehicleGroupCommonPhotoBinder(true)(request)
			if (err == nil) != test.valid {
				t.Fatalf("unexpected validation: %v", err)
			}
			if err != nil {
				return
			}
			input := value.(services.VehicleGroupEditablePhotoInput)
			defer func() {
				for _, component := range input.Components {
					if closer, ok := component.Upload.Reader.(io.Closer); ok {
						closer.Close()
					}
				}
			}()
			if !input.Logo || input.GroupID != 7 || input.GlassKind != "windshield" || len(input.Components) != 3 || input.Components[0].SourceItemID != 42 || input.Components[1].Upload.Reader == nil || input.OptionSignature != strings.Repeat("b", 64) {
				t.Fatalf("unexpected input: %+v", input)
			}
		})
	}
}

func TestBrandPhotoLookupValidatesExactCombination(t *testing.T) {
	for _, query := range []string{
		"product_brand_id=3&photo_color=green&is_acoustic=true&has_hud=false&has_full_heat_wire=true",
		"product_brand_id=0&photo_color=green&is_acoustic=true&has_hud=false&has_full_heat_wire=true",
		"product_brand_id=3&photo_color=invalid&is_acoustic=true&has_hud=false&has_full_heat_wire=true",
		"product_brand_id=3&photo_color=green&is_acoustic=yes&has_hud=false&has_full_heat_wire=true",
	} {
		_, err := brandPhotoLookupBinder(httptest.NewRequest("GET", "/?"+query, nil))
		wantValid := query == "product_brand_id=3&photo_color=green&is_acoustic=true&has_hud=false&has_full_heat_wire=true"
		if (err == nil) != wantValid {
			t.Fatalf("unexpected validation for %s: %v", query, err)
		}
	}
}
