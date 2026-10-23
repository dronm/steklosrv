package httpapi

import (
	"bytes"
	"io"
	"mime/multipart"
	"net/http/httptest"
	"testing"

	"github.com/dronm/steklomarket/internal/services"
)

func TestPhotoFramingJSON(t *testing.T) {
	for _, test := range []struct {
		raw   string
		valid bool
	}{
		{`{"mode":"crop","zoom":1,"offset_x":0,"offset_y":0}`, true},
		{`{"mode":"contain","zoom":0.1,"offset_x":-2,"offset_y":2}`, true},
		{`null`, false}, {`{}`, false}, {`[]`, false},
		{`{"mode":"stretch","zoom":1}`, false},
		{`{"mode":"crop","zoom":0}`, false},
		{`{"mode":"crop","zoom":5.1}`, false},
		{`{"mode":"crop","zoom":1,"offset_x":3}`, false},
		{`{"mode":"crop","zoom":1,"width":1}`, false},
		{`{"mode":"crop","zoom":1} {}`, false},
	} {
		_, err := parsePhotoFraming(test.raw)
		if (err == nil) != test.valid {
			t.Fatalf("framing %s validity=%v err=%v", test.raw, test.valid, err)
		}
	}
}

func TestCollageFramingDefaultsAndLength(t *testing.T) {
	for _, test := range []struct {
		framings string
		valid    bool
	}{
		{`[null,{"mode":"contain","zoom":1,"offset_x":0,"offset_y":0}]`, true},
		{`[null]`, false}, {`null`, false}, {`[null,{}]`, false},
	} {
		var body bytes.Buffer
		writer := multipart.NewWriter(&body)
		writer.WriteField("glass_kind", "windshield")
		writer.WriteField("logo", "false")
		writer.WriteField("sources", `[0,15]`)
		writer.WriteField("framings", test.framings)
		part, _ := writer.CreateFormFile("file_0", "photo.png")
		part.Write([]byte("placeholder"))
		writer.Close()
		request := httptest.NewRequest("POST", "/", &body)
		request.Header.Set("Content-Type", writer.FormDataContentType())
		value, err := equipmentCollageMultipart(request, services.VehicleGroupEditablePhotoInput{GroupID: 1, Slot: "equipment_collage_1"})
		if (err == nil) != test.valid {
			t.Fatalf("framings %s valid=%v err=%v", test.framings, test.valid, err)
		}
		if err == nil {
			input := value.(services.VehicleGroupEditablePhotoInput)
			if input.Components[0].Framing != nil || input.Components[1].Framing.Mode != "contain" {
				t.Fatal("per-source framing lost")
			}
			for _, component := range input.Components {
				if closer, ok := component.Upload.Reader.(io.Closer); ok {
					closer.Close()
				}
			}
		}
	}
}
