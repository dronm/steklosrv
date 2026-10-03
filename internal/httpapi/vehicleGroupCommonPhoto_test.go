package httpapi

import (
	"bytes"
	"io"
	"mime/multipart"
	"net/http/httptest"
	"testing"

	"github.com/dronm/steklomarket/internal/services"
)

func TestCommonPhotoMultipartBinder(t *testing.T) {
	for _, test := range []struct {
		slot   string
		source string
		file   bool
		valid  bool
	}{
		{slot: "options_external", file: true, valid: true},
		{slot: "glass_inside", source: "20", valid: true},
		{slot: "options_inside", source: "30", valid: true},
		{slot: "glass_inside", source: "20", file: true},
		{slot: "options_inside", source: "-1"},
		{slot: "main", file: true},
	} {
		t.Run(test.slot+test.source, func(t *testing.T) {
			var body bytes.Buffer
			writer := multipart.NewWriter(&body)
			writer.WriteField("logo", "true")
			writer.WriteField("template_code", "client_override")
			if test.source != "" {
				writer.WriteField("source_item_id", test.source)
			}
			if test.file {
				part, _ := writer.CreateFormFile("file", "options.png")
				part.Write([]byte("photo fixture"))
			}
			writer.Close()
			request := httptest.NewRequest("POST", "/", &body)
			request.Header.Set("Content-Type", writer.FormDataContentType())
			request.SetPathValue("vehicleGroupID", "7")
			request.SetPathValue("slot", test.slot)
			value, err := vehicleGroupCommonPhotoBinder(true)(request)
			if !test.valid {
				if err == nil {
					t.Fatal("invalid common photo accepted")
				}
				return
			}
			if err != nil {
				t.Fatal(err)
			}
			input := value.(services.VehicleGroupSubgroupPhotoInput)
			if input.GroupID != 7 || input.VariantID != 0 || input.Slot != test.slot || len(input.Texts) != 5 || !input.Logo || input.TemplateCode != nil {
				t.Fatalf("unexpected common photo input: %+v", input)
			}
			if closer, ok := input.Upload.Reader.(io.Closer); ok {
				closer.Close()
			}
		})
	}
}
