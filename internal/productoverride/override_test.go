package productoverride

import (
	"encoding/json"
	"reflect"
	"testing"

	"github.com/dronm/steklomarket/internal/models"
	"github.com/dronm/steklomarket/internal/productresolver"
)

func TestApplyFieldValue(t *testing.T) {
	brandID := 17
	description := "manually verified"
	mountType := "glued"

	tests := []struct {
		name   string
		field  models.ProductOverrideField
		value  json.RawMessage
		assert func(t *testing.T, candidate productresolver.Candidate)
	}{
		{
			name:  "positive brand id",
			field: models.ProductOverrideFieldProductBrandID,
			value: json.RawMessage(`17`),
			assert: func(t *testing.T, candidate productresolver.Candidate) {
				t.Helper()
				if candidate.ProductBrandID != brandID {
					t.Fatalf("ProductBrandID = %d, want %d", candidate.ProductBrandID, brandID)
				}
			},
		},
		{
			name:  "nullable original brand",
			field: models.ProductOverrideFieldOriginalProductBrandID,
			value: json.RawMessage(`null`),
			assert: func(t *testing.T, candidate productresolver.Candidate) {
				t.Helper()
				if candidate.OriginalProductBrandID != nil {
					t.Fatalf("OriginalProductBrandID = %v, want nil", candidate.OriginalProductBrandID)
				}
			},
		},
		{
			name:  "description",
			field: models.ProductOverrideFieldDescription,
			value: json.RawMessage(`"manually verified"`),
			assert: func(t *testing.T, candidate productresolver.Candidate) {
				t.Helper()
				if candidate.Description == nil || *candidate.Description != description {
					t.Fatalf("Description = %v, want %q", candidate.Description, description)
				}
			},
		},
		{
			name:  "mount type",
			field: models.ProductOverrideFieldGlassMountTypeCode,
			value: json.RawMessage(`"glued"`),
			assert: func(t *testing.T, candidate productresolver.Candidate) {
				t.Helper()
				if candidate.GlassMountTypeCode == nil || *candidate.GlassMountTypeCode != mountType {
					t.Fatalf("GlassMountTypeCode = %v, want %q", candidate.GlassMountTypeCode, mountType)
				}
			},
		},
		{
			name:  "glass properties",
			field: models.ProductOverrideFieldGlassProperty,
			value: json.RawMessage(`["athermal","hud"]`),
			assert: func(t *testing.T, candidate productresolver.Candidate) {
				t.Helper()
				if len(candidate.GlassProperty) != 2 {
					t.Fatalf("GlassProperty length = %d, want 2", len(candidate.GlassProperty))
				}
				if candidate.GlassProperty[0] != models.GlassPropertyAthermal ||
					candidate.GlassProperty[1] != models.GlassPropertyHUD {
					t.Fatalf("GlassProperty = %#v", candidate.GlassProperty)
				}
			},
		},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			candidate := productresolver.Candidate{}
			if err := ApplyFieldValue(&candidate, test.field, test.value); err != nil {
				t.Fatalf("ApplyFieldValue() error = %v", err)
			}
			test.assert(t, candidate)
		})
	}
}

func TestApplyFieldValueRejectsInvalidValues(t *testing.T) {
	tests := []struct {
		name  string
		field models.ProductOverrideField
		value json.RawMessage
	}{
		{
			name:  "zero brand id",
			field: models.ProductOverrideFieldProductBrandID,
			value: json.RawMessage(`0`),
		},
		{
			name:  "invalid glass property",
			field: models.ProductOverrideFieldGlassProperty,
			value: json.RawMessage(`["unknown"]`),
		},
		{
			name:  "unsupported field",
			field: models.ProductOverrideField("article_num"),
			value: json.RawMessage(`"4035168"`),
		},
		{
			name:  "empty JSON",
			field: models.ProductOverrideFieldDescription,
			value: nil,
		},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			candidate := productresolver.Candidate{}
			if err := ApplyFieldValue(&candidate, test.field, test.value); err == nil {
				t.Fatal("ApplyFieldValue() error = nil, want error")
			}
		})
	}
}

func TestCloneCandidateDoesNotShareSlices(t *testing.T) {
	original := productresolver.Candidate{
		ProductClass: []productresolver.ProductClass{{Code: "main", IsSelected: true}},
		Features: []productresolver.Feature{
			{
				GlassFeatureCode:    "hud",
				Value:               true,
				EurocodeOptionCodes: []string{"P"},
			},
		},
		FeatureParameterValues: []models.ProductFeatureParameterResolvedValue{
			{
				ParameterCode:       "camera_shape",
				CatalogueValueCodes: []string{"small_trapezoid"},
			},
		},
		GlassProperty: []models.GlassProperty{
			models.GlassPropertyHUD,
		},
	}

	cloned := cloneCandidate(original)
	cloned.ProductClass[0].Code = "changed"
	cloned.Features[0].GlassFeatureCode = "changed"
	cloned.Features[0].EurocodeOptionCodes[0] = "changed"
	cloned.FeatureParameterValues[0].ParameterCode = "changed"
	cloned.FeatureParameterValues[0].CatalogueValueCodes[0] = "changed"
	cloned.GlassProperty[0] = models.GlassPropertyAcoustic

	if original.ProductClass[0].Code != "main" {
		t.Fatalf("original ProductClass was mutated: %#v", original.ProductClass)
	}
	if original.Features[0].GlassFeatureCode != "hud" {
		t.Fatalf("original Features were mutated: %#v", original.Features)
	}
	if !reflect.DeepEqual(original.Features[0].EurocodeOptionCodes, []string{"P"}) {
		t.Fatalf("original feature option codes were mutated: %#v", original.Features)
	}
	if original.FeatureParameterValues[0].ParameterCode != "camera_shape" {
		t.Fatalf("original FeatureParameterValues were mutated: %#v", original.FeatureParameterValues)
	}
	if original.FeatureParameterValues[0].CatalogueValueCodes[0] != "small_trapezoid" {
		t.Fatalf("original parameter catalogue codes were mutated: %#v", original.FeatureParameterValues)
	}
	if original.GlassProperty[0] != models.GlassPropertyHUD {
		t.Fatalf("original GlassProperty was mutated: %#v", original.GlassProperty)
	}
}
