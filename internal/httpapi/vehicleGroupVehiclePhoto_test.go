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

func TestEditablePhotoMultipartBinder(t *testing.T) {
	for _, dual := range []bool{false, true} {
		var body bytes.Buffer
		writer := multipart.NewWriter(&body)
		writer.WriteField("texts", `["лобовое стекло","Toyota Camry XV70","2017-24","(Тойота Камри)","опции"]`)
		writer.WriteField("template_code", "  main_photo_blue  ")
		writer.WriteField("logo", "false")
		writer.WriteField("option_signature", strings.Repeat("a", 64))
		if dual {
			writer.WriteField("source_item_id", "10")
		}
		part, _ := writer.CreateFormFile("file", "car.png")
		part.Write([]byte("image placeholder"))
		writer.Close()
		request := httptest.NewRequest("POST", "/", &body)
		request.Header.Set("Content-Type", writer.FormDataContentType())
		request.SetPathValue("vehicleGroupID", "1")
		request.SetPathValue("vehicleID", "2")
		request.SetPathValue("slot", "main")
		bound, err := vehicleGroupVehiclePhotoBinder(true)(request)
		if dual {
			if err == nil {
				t.Fatal("accepted file and F source together")
			}
			continue
		}
		if err != nil {
			t.Fatal(err)
		}
		input := bound.(services.VehicleGroupEditablePhotoInput)
		if input.GroupID != 1 || input.VehicleID != 2 || input.TemplateCode != nil || input.Logo || len(input.Texts) != 5 || input.Upload.Reader == nil || input.OptionSignature != strings.Repeat("a", 64) {
			t.Fatalf("invalid bound input: %+v", input)
		}
		if closer, ok := input.Upload.Reader.(io.Closer); ok {
			closer.Close()
		}
	}
}

func TestPhotoOptionSignatureBinderRejectsMalformedContext(t *testing.T) {
	for _, value := range []string{"", strings.Repeat("A", 64), "previous", strings.Repeat("0", 62), strings.Repeat("z", 64)} {
		request := httptest.NewRequest("POST", "/", nil)
		request.Form = map[string][]string{"option_signature": {value}}
		signature, err := photoOptionSignatureFromRequest(request)
		valid := value == "" || value == strings.Repeat("A", 64)
		if (err == nil) != valid {
			t.Fatalf("signature %q validity: %v", value, err)
		}
		if valid && signature != strings.ToLower(value) {
			t.Fatal("option signature is not normalized")
		}
	}
}

func TestEditablePhotoMultipartBinderLogo(t *testing.T) {
	for _, value := range []string{"", "true", "false", "1", "invalid"} {
		var body bytes.Buffer
		writer := multipart.NewWriter(&body)
		writer.WriteField("texts", `["", "", "", "", ""]`)
		writer.WriteField("logo", value)
		writer.Close()
		request := httptest.NewRequest("POST", "/", &body)
		request.Header.Set("Content-Type", writer.FormDataContentType())
		request.SetPathValue("vehicleGroupID", "1")
		request.SetPathValue("vehicleID", "2")
		request.SetPathValue("slot", "catalog")
		bound, err := vehicleGroupVehiclePhotoBinder(true)(request)
		if value == "1" || value == "invalid" {
			if err == nil {
				t.Fatal("non-boolean logo accepted")
			}
			continue
		}
		if err != nil {
			t.Fatal(err)
		}
		if input := bound.(services.VehicleGroupEditablePhotoInput); input.TemplateCode != nil || input.Logo != (value == "true") {
			t.Fatalf("logo or server-only template incorrectly bound: %+v", input)
		}
	}
}
