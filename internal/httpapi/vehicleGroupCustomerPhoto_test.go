package httpapi

import (
	"bytes"
	"io"
	"mime/multipart"
	"net/http/httptest"
	"strconv"
	"testing"

	"github.com/dronm/steklomarket/internal/services"
)

func TestCustomerPhotoMultipartWithoutCaptions(t *testing.T) {
	for _, texts := range []string{"", `[]`, `["type","car","years","name","options"]`} {
		for _, logo := range []bool{false, true} {
			var body bytes.Buffer
			writer := multipart.NewWriter(&body)
			writer.WriteField("glass_kind", "windshield")
			writer.WriteField("logo", strconv.FormatBool(logo))
			writer.WriteField("framing", `{"mode":"crop","zoom":1,"offset_x":0,"offset_y":0}`)
			if texts != "" {
				writer.WriteField("texts", texts)
			}
			part, err := writer.CreateFormFile("file", "customer.png")
			if err != nil {
				t.Fatal(err)
			}
			part.Write([]byte("source photo"))
			writer.Close()
			request := httptest.NewRequest("POST", "/", &body)
			request.Header.Set("Content-Type", writer.FormDataContentType())
			value, err := editablePhotoMultipart(request, services.VehicleGroupEditablePhotoInput{GroupID: 1, VehicleID: 2, Slot: "customer"}, true)
			if err != nil {
				t.Fatalf("customer texts=%q logo=%v: %v", texts, logo, err)
			}
			input := value.(services.VehicleGroupEditablePhotoInput)
			if closer, ok := input.Upload.Reader.(io.Closer); ok {
				closer.Close()
			}
			if input.Upload.Reader == nil || input.Logo != logo || input.Framing == nil || input.Framing.Mode != "crop" {
				t.Fatal("customer source, logo or framing was dropped")
			}
			if len(input.Texts) != 5 {
				t.Fatalf("customer storage shape has %d fields", len(input.Texts))
			}
			for _, text := range input.Texts {
				if text != "" {
					t.Fatal("customer binder retained an unused caption")
				}
			}
		}
	}
}
