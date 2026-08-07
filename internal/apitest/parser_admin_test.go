//go:build integration

package apitest

import (
	"net/http"
	"sort"
	"testing"
)

func TestParserAdminReadEndpoints(t *testing.T) {
	c := NewClient(t)
	c.Login(t)

	for _, path := range []string{
		"/api/glass-features",
		"/api/glass-feature-panel-items",
		"/api/product-parse-results",
		"/api/product-parse-issues",
		"/api/product-parse-current-summaries",
		"/api/product-parse-current-issues",
		"/api/product-field-overrides",
		"/api/product-feature-overrides",
		"/api/glass-feature-parameters",
		"/api/glass-feature-parameter-features",
		"/api/glass-feature-parameter-values",
		"/api/product-feature-parameter-values",
		"/api/product-feature-parameter-overrides",
	} {
		t.Run(path, func(t *testing.T) {
			c.DoJSON(t, http.MethodGet, path, nil, http.StatusOK)
		})
	}
}

func TestGlassFeaturePanelLayout(t *testing.T) {
	c := NewClient(t)
	c.Login(t)

	response := c.DoJSON(
		t,
		http.MethodGet,
		"/api/glass-feature-panel-items?params=%7B%22from%22%3A0%2C%22count%22%3A1000%7D",
		nil,
		http.StatusOK,
	)
	rows, ok := response["rows"].([]any)
	if !ok {
		t.Fatalf("expected panel rows array, got %T", response["rows"])
	}

	windows := make([]map[string]any, 0, 7)
	panels := make(map[string]bool)
	for _, rawRow := range rows {
		row, ok := rawRow.(map[string]any)
		if !ok {
			continue
		}

		panelCode, _ := row["panel_code"].(string)
		panels[panelCode] = true
		if panelCode == "windows" {
			windows = append(windows, row)
		}
	}

	sort.Slice(windows, func(left int, right int) bool {
		leftOrder, _ := windows[left]["sort_order"].(float64)
		rightOrder, _ := windows[right]["sort_order"].(float64)

		return leftOrder < rightOrder
	})

	for _, panelCode := range []string{"windows", "fittings", "cameras", "heating", "antennas"} {
		if !panels[panelCode] {
			t.Fatalf("panel %q is missing from layout", panelCode)
		}
	}

	wantWindows := []struct {
		label              string
		featureCode        any
		parameterCode      any
		eurocodeOptionCode any
	}{
		{label: "окна в шёлке", featureCode: "silkscreen_windows", parameterCode: nil, eurocodeOptionCode: "P"},
		{label: "датчик дождя", featureCode: "rain_sensor", parameterCode: nil, eurocodeOptionCode: "M"},
		{label: "датчик света", featureCode: "light_sensor", parameterCode: "light_sensor_arrangement", eurocodeOptionCode: nil},
		{label: "форма", featureCode: nil, parameterCode: "sensor_shape", eurocodeOptionCode: nil},
		{label: "датчик влажности", featureCode: "humidity_sensor", parameterCode: nil, eurocodeOptionCode: "O"},
		{label: "монтаж", featureCode: nil, parameterCode: "silkscreen_window_mount", eurocodeOptionCode: nil},
		{label: "VIN-окно", featureCode: "vin_window", parameterCode: nil, eurocodeOptionCode: "V"},
	}
	if len(windows) != len(wantWindows) {
		t.Fatalf("windows rows = %d, want %d", len(windows), len(wantWindows))
	}

	for index, want := range wantWindows {
		row := windows[index]
		if row["label"] != want.label {
			t.Fatalf("windows row %d label = %v, want %q", index, row["label"], want.label)
		}
		if row["feature_code"] != want.featureCode {
			t.Fatalf("windows row %d feature_code = %v, want %v", index, row["feature_code"], want.featureCode)
		}
		if row["parameter_code"] != want.parameterCode {
			t.Fatalf("windows row %d parameter_code = %v, want %v", index, row["parameter_code"], want.parameterCode)
		}
		if row["eurocode_option_code"] != want.eurocodeOptionCode {
			t.Fatalf(
				"windows row %d eurocode_option_code = %v, want %v",
				index,
				row["eurocode_option_code"],
				want.eurocodeOptionCode,
			)
		}
	}

	wantFeatureCodes := map[string]string{
		"silkscreen_windows":   "P",
		"rain_sensor":          "M",
		"humidity_sensor":      "O",
		"vin_window":           "V",
		"universal_mount":      "I",
		"additional_equipment": "W",
		"encapsulation":        "Z",
		"adas_camera":          "C",
		"wiper_heat":           "H",
		"full_heat_wire":       "H",
		"full_heat_film":       "K",
		"antenna":              "A",
		"era_glonass_antenna":  "E",
		"gps_antenna":          "G",
		"tv_antenna":           "J",
	}
	foundFeatureCodes := make(map[string]string, len(wantFeatureCodes))
	for _, rawRow := range rows {
		row, ok := rawRow.(map[string]any)
		if !ok {
			continue
		}

		featureCode, _ := row["feature_code"].(string)
		optionCode, _ := row["eurocode_option_code"].(string)
		if featureCode != "" && optionCode != "" {
			foundFeatureCodes[featureCode] = optionCode
		}
	}

	foundConnectorPanelItem := false
	for _, rawRow := range rows {
		row, ok := rawRow.(map[string]any)
		if !ok {
			continue
		}
		if row["panel_code"] == "fittings" && row["label"] == "разъёмы" {
			foundConnectorPanelItem = true
			if row["item_type"] != "parameter" || row["parameter_code"] != "connector_type" {
				t.Fatalf("connector panel item is not parameter-backed: %v", row)
			}
		}
	}
	if !foundConnectorPanelItem {
		t.Fatal("fittings connector parameter item is missing")
	}

	for featureCode, wantCode := range wantFeatureCodes {
		if gotCode := foundFeatureCodes[featureCode]; gotCode != wantCode {
			t.Fatalf(
				"feature %q panel code = %q, want %q",
				featureCode,
				gotCode,
				wantCode,
			)
		}
	}
}
