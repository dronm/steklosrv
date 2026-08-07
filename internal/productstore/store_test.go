package productstore

import (
	"encoding/json"
	"reflect"
	"testing"

	"github.com/dronm/steklomarket/internal/models"
	"github.com/dronm/steklomarket/internal/productresolver"
)

func TestMarshalProductClass(t *testing.T) {
	data, err := marshalProductClass([]productresolver.ProductClass{
		{IsSelected: true, Code: "OM"},
		{Code: "OEM"},
	})
	if err != nil {
		t.Fatalf("marshalProductClass() error: %v", err)
	}

	var got []models.ProductClassList
	if err := json.Unmarshal(data, &got); err != nil {
		t.Fatalf("json.Unmarshal() error: %v", err)
	}

	want := []models.ProductClassList{
		{IsSelected: true, Code: "OM"},
		{Code: "OEM"},
	}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("marshalProductClass() = %#v, want %#v", got, want)
	}
}

func TestMarshalFeaturesPreservesEurocodeOptionCodes(t *testing.T) {
	data, err := marshalFeatures([]productresolver.Feature{
		{
			GlassFeatureCode:    "silkscreen_windows",
			Value:               true,
			EurocodeOptionCodes: []string{"P"},
			Source:              productresolver.DecisionSourceEurocode,
			Rule:                "rule 17",
		},
	})
	if err != nil {
		t.Fatalf("marshalFeatures() error: %v", err)
	}

	var got models.ProductFeatureList
	if err := json.Unmarshal(data, &got); err != nil {
		t.Fatalf("json.Unmarshal() error: %v", err)
	}

	want := models.ProductFeatureList{
		{
			GlassFeatureCode:    "silkscreen_windows",
			Value:               true,
			EurocodeOptionCodes: []string{"P"},
		},
	}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("marshalFeatures() = %#v, want %#v", got, want)
	}
}
