package httpapi

import (
	"bytes"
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
		writer.WriteField("logo", "true")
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
		if input.GroupID != 1 || input.VariantID != 2 || !input.Logo || len(input.Texts) != 5 || input.Upload.Reader == nil {
			t.Fatalf("invalid bound input: %+v", input)
		}
	}
}
