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
		writer.WriteField("glass_kind", "windshield")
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
		writer.WriteField("glass_kind", "windshield")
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

func TestVehiclePhotoTextFieldsMatchSlotContract(t *testing.T) {
	for _, test := range []struct {
		name  string
		slot  string
		texts string
		count int
	}{
		{name: "catalog three fields", slot: "catalog", texts: `["Toyota Camry XV70","2017-24","(Тойота Камри)"]`, count: 3},
		{name: "catalog legacy five fields", slot: "catalog", texts: `["unused","Toyota Camry XV70","2017-24","(Тойота Камри)","unused"]`, count: 5},
		{name: "main five fields", slot: "main", texts: `["лобовое стекло","Toyota Camry XV70","2017-24","(Тойота Камри)","опции"]`, count: 5},
		{name: "customer legacy five fields", slot: "customer", texts: `["","","","",""]`, count: 5},
		{name: "catalog four fields", slot: "catalog", texts: `["","","",""]`},
		{name: "catalog six fields", slot: "catalog", texts: `["","","","","",""]`},
		{name: "main three fields", slot: "main", texts: `["Toyota Camry XV70","2017-24","(Тойота Камри)"]`},
		{name: "customer three fields", slot: "customer", texts: `["","",""]`},
		{name: "catalog null", slot: "catalog", texts: `null`},
		{name: "catalog object", slot: "catalog", texts: `{}`},
		{name: "catalog malformed", slot: "catalog", texts: `[`},
		{name: "catalog nonstring", slot: "catalog", texts: `["Toyota Camry XV70",2017,"(Тойота Камри)"]`},
	} {
		t.Run(test.name, func(t *testing.T) {
			var body bytes.Buffer
			writer := multipart.NewWriter(&body)
			writer.WriteField("glass_kind", "windshield")
			writer.WriteField("texts", test.texts)
			writer.WriteField("logo", "true")
			writer.WriteField("vehicle_signature", strings.Repeat("c", 64))
			writer.WriteField("option_signature", strings.Repeat("d", 64))
			writer.Close()
			request := httptest.NewRequest("POST", "/", &body)
			request.Header.Set("Content-Type", writer.FormDataContentType())
			request.SetPathValue("vehicleGroupID", "1")
			request.SetPathValue("vehicleID", "2")
			request.SetPathValue("slot", test.slot)
			value, err := vehicleGroupVehiclePhotoBinder(true)(request)
			if (err == nil) != (test.count > 0) {
				t.Fatalf("unexpected field validation: %v", err)
			}
			if err != nil {
				return
			}
			input := value.(services.VehicleGroupEditablePhotoInput)
			if len(input.Texts) != test.count || !input.Logo || input.VehicleSignature != strings.Repeat("c", 64) || input.OptionSignature != strings.Repeat("d", 64) {
				t.Fatalf("lost catalog texts or processing context: %+v", input)
			}
			if test.count == 3 && (input.Texts[0] != "Toyota Camry XV70" || input.Texts[1] != "2017-24" || input.Texts[2] != "(Тойота Камри)") {
				t.Fatalf("catalog fields were reordered: %v", input.Texts)
			}
		})
	}
}

func TestVehiclePhotoScopeBinderAndSettings(t *testing.T) {
	for _, test := range []struct {
		write bool
		url   string
		body  string
		kind  string
		valid bool
	}{
		{url: "/", valid: true},
		{url: "/?glass_kind=rear_glass", kind: "rear_glass", valid: true},
		{url: "/?glass_kind=moulding"},
		{write: true, url: "/", body: `{"glass_kind":"side_glass"}`, kind: "side_glass", valid: true},
		{write: true, url: "/", body: `{}`},
		{write: true, url: "/", body: `{"glass_kind":"windshield","extra":true}`},
		{write: true, url: "/?glass_kind=windshield", body: `{"glass_kind":"rear_glass"}`},
		{write: true, url: "/", body: `{"glass_kind":"windshield"} {}`},
	} {
		request := httptest.NewRequest("POST", test.url, strings.NewReader(test.body))
		request.SetPathValue("vehicleGroupID", "9")
		bound, err := vehiclePhotoScopeBinder(test.write)(request)
		if (err == nil) != test.valid {
			t.Fatalf("scope %+v accepted=%v err=%v", test, err == nil, err)
		}
		if test.valid {
			input := bound.(services.VehicleGroupPhotoScopeInput)
			if input.GroupID != 9 || input.GlassKind != test.kind {
				t.Fatalf("incorrect scope: %+v", input)
			}
		}
	}
}

func TestVehiclePhotoDeleteRequiresExplicitKind(t *testing.T) {
	for _, kind := range []string{"", "windshield", "rear_glass", "invalid"} {
		request := httptest.NewRequest("DELETE", "/?glass_kind="+kind, nil)
		request.SetPathValue("vehicleGroupID", "1")
		request.SetPathValue("vehicleID", "2")
		request.SetPathValue("slot", "main")
		bound, err := vehicleGroupVehiclePhotoBinder(false)(request)
		valid := kind == "windshield" || kind == "rear_glass"
		if (err == nil) != valid {
			t.Fatalf("delete kind=%q valid=%v err=%v", kind, valid, err)
		}
		if valid && bound.(services.VehicleGroupEditablePhotoInput).GlassKind != kind {
			t.Fatal("delete selected the wrong scope")
		}
	}
}

func TestVehiclePhotoReuseBinder(t *testing.T) {
	for _, test := range []struct {
		body  string
		valid bool
	}{
		{body: `{"glass_kind":"windshield","source_vehicle_id":31}`, valid: true},
		{body: `{"source_vehicle_id":31}`},
		{body: `{"glass_kind":"rear_glass","source_vehicle_id":0}`},
		{body: `{"glass_kind":"invalid","source_vehicle_id":31}`},
	} {
		request := httptest.NewRequest("POST", "/", strings.NewReader(test.body))
		request.SetPathValue("vehicleGroupID", "1")
		request.SetPathValue("vehicleID", "2")
		request.SetPathValue("slot", "main")
		bound, err := vehiclePhotoReuseBinder()(request)
		if (err == nil) != test.valid {
			t.Fatalf("reuse %s accepted=%v err=%v", test.body, err == nil, err)
		}
		if test.valid {
			input := bound.(services.VehicleGroupPhotoReuseInput)
			if input.GroupID != 1 || input.VehicleID != 2 || input.SourceVehicleID != 31 || input.Slot != "main" {
				t.Fatalf("incorrect reuse target: %+v", input)
			}
		}
	}
}
