package models

import (
	"encoding/json"
	"testing"
)

func TestVehicleGroupSubgroupPhotoTemplateJSON(t *testing.T) {
	code := "main_photo_blue"
	photo := VehicleGroupSubgroupPhoto{
		TemplateCode: &code,
		Template: &MediaBankEntryResponse{
			Code: code, Name: "Главное фото", StoredURL: "/images/template.png", PreviewURL: "/images/template-preview.png",
		},
	}
	encoded, err := json.Marshal(photo)
	if err != nil {
		t.Fatal(err)
	}
	var response map[string]any
	if err := json.Unmarshal(encoded, &response); err != nil {
		t.Fatal(err)
	}
	if response["template_code"] != code {
		t.Fatalf("template code missing from response: %s", encoded)
	}
	template, ok := response["template"].(map[string]any)
	if !ok || template["name"] != "Главное фото" || template["preview_url"] != "/images/template-preview.png" {
		t.Fatalf("template selection has no preview metadata: %s", encoded)
	}
	if _, ok := response["logo"]; ok {
		t.Fatalf("obsolete logo flag is still in the API: %s", encoded)
	}
	encoded, err = json.Marshal(VehicleGroupSubgroupPhoto{})
	if err != nil {
		t.Fatal(err)
	}
	if err := json.Unmarshal(encoded, &response); err != nil {
		t.Fatal(err)
	}
	if response["template_code"] != nil || response["template"] != nil {
		t.Fatalf("missing selection should be null: %s", encoded)
	}
}
