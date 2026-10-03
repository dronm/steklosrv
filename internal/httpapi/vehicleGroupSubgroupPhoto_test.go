package httpapi

import (
	"bytes"
	"io"
	"mime/multipart"
	"net/http/httptest"
	"testing"

	"github.com/dronm/steklomarket/internal/services"
)

func TestSubgroupPhotoMultipartBinder(t *testing.T) {
	for _, dual := range []bool{false, true} {
		var body bytes.Buffer
		writer := multipart.NewWriter(&body)
		writer.WriteField("texts", `["лобовое стекло","Toyota Camry XV70","2017-24","(Тойота Камри)","опции"]`)
		writer.WriteField("template_code", "  main_photo_blue  ")
		writer.WriteField("logo", "false")
		if dual {
			writer.WriteField("source_item_id", "10")
		}
		part, _ := writer.CreateFormFile("file", "car.png")
		part.Write([]byte("image placeholder"))
		writer.Close()
		request := httptest.NewRequest("POST", "/", &body)
		request.Header.Set("Content-Type", writer.FormDataContentType())
		request.SetPathValue("vehicleGroupID", "1")
		request.SetPathValue("variantID", "2")
		request.SetPathValue("slot", "main")
		bound, err := vehicleGroupSubgroupPhotoBinder(true)(request)
		if dual {
			if err == nil {
				t.Fatal("accepted file and F source together")
			}
			continue
		}
		if err != nil {
			t.Fatal(err)
		}
		input := bound.(services.VehicleGroupSubgroupPhotoInput)
		if input.GroupID != 1 || input.VariantID != 2 || input.TemplateCode != nil || input.Logo || len(input.Texts) != 5 || input.Upload.Reader == nil {
			t.Fatalf("invalid bound input: %+v", input)
		}
		if closer, ok := input.Upload.Reader.(io.Closer); ok {
			closer.Close()
		}
	}
}

func TestSubgroupPhotoMultipartBinderLogo(t *testing.T) {
	for _, value := range []string{"", "true", "false", "1", "invalid"} {
		var body bytes.Buffer
		writer := multipart.NewWriter(&body)
		writer.WriteField("texts", `["", "", "", "", ""]`)
		writer.WriteField("logo", value)
		writer.Close()
		request := httptest.NewRequest("POST", "/", &body)
		request.Header.Set("Content-Type", writer.FormDataContentType())
		request.SetPathValue("vehicleGroupID", "1")
		request.SetPathValue("variantID", "2")
		request.SetPathValue("slot", "catalog")
		bound, err := vehicleGroupSubgroupPhotoBinder(true)(request)
		if value == "1" || value == "invalid" {
			if err == nil {
				t.Fatal("non-boolean logo accepted")
			}
			continue
		}
		if err != nil {
			t.Fatal(err)
		}
		if input := bound.(services.VehicleGroupSubgroupPhotoInput); input.TemplateCode != nil || input.Logo != (value == "true") {
			t.Fatalf("logo or server-only template incorrectly bound: %+v", input)
		}
	}
}
