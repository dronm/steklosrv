package httpapi

import (
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/dronm/steklomarket/internal/models"
)

func TestPackagingPhotoSettingsBinder(t *testing.T) {
	for _, test := range []struct {
		body  string
		valid bool
		logo  bool
	}{
		{body: `{"logo":true}`, valid: true, logo: true},
		{body: `{"logo":false}`, valid: true},
		{body: `{}`},
		{body: `{"logo":null}`},
		{body: `{"logo":"true"}`},
		{body: `{"packaging_template_code":"packaging_frame"}`},
		{body: `{"packaging_template_code":123}`},
		{body: `{"packaging_template_code":"frame","unknown":true}`},
	} {
		t.Run(test.body, func(t *testing.T) {
			request := httptest.NewRequest("PATCH", "/vehicle-groups/7/photos/settings", strings.NewReader(test.body))
			request.SetPathValue("vehicleGroupID", "7")
			value, err := vehicleGroupPhotoSettingsBinder()(request)
			if !test.valid {
				if err == nil {
					t.Fatal("invalid settings accepted")
				}
				return
			}
			if err != nil {
				t.Fatal(err)
			}
			input := value.(models.VehicleGroupPhotoSettingsRequest)
			if input.VehicleGroupID != 7 || input.Logo == nil || *input.Logo != test.logo {
				t.Fatalf("unexpected settings: %+v", input)
			}
		})
	}
}

func TestGroupCertificateActionBinder(t *testing.T) {
	request := httptest.NewRequest("POST", "/vehicle-groups/7/photos/certificate/process", strings.NewReader(`{}`))
	request.SetPathValue("vehicleGroupID", "7")
	request.SetPathValue("slot", "certificate")
	value, err := vehicleGroupPhotoActionBinder(true)(request)
	if err != nil {
		t.Fatal(err)
	}
	input := value.(models.VehicleGroupPhotoActionRequest)
	if input.VehicleGroupID != 7 || input.Slot != "certificate" || input.BindingID != 0 {
		t.Fatalf("unexpected fallback action: %+v", input)
	}
}
