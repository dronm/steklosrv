//go:build integration

package apitest

import (
	"encoding/json"
	"fmt"
	"net/http"
	"net/url"
	"testing"
)

func TestGlassFeatureParameterInitialValues(t *testing.T) {
	c := NewClient(t)
	c.Login(t)

	parameters := c.DoJSON(t, http.MethodGet, "/api/glass-feature-parameters", nil, http.StatusOK)
	rows, ok := parameters["rows"].([]any)
	if !ok {
		t.Fatalf("expected parameter rows, got %T", parameters["rows"])
	}
	foundCalibration := false
	foundCameraCount := false
	foundMouldingType := false
	foundCameraShape := false
	foundConnectorType := false
	for _, raw := range rows {
		row, ok := raw.(map[string]any)
		if !ok {
			continue
		}
		switch row["code"] {
		case "camera_calibration":
			foundCalibration = true
			if row["value_type"] != "catalogue" {
				t.Fatalf("expected camera_calibration catalogue type, got %v", row["value_type"])
			}
			if row["allows_multiple"] != false {
				t.Fatalf("camera_calibration must be single-valued, got %v", row["allows_multiple"])
			}
		case "camera_count":
			foundCameraCount = true
			if IntFromJSON(t, row, "integer_min") != 1 {
				t.Fatalf("camera_count integer_min must be 1, got %v", row["integer_min"])
			}
		case "camera_shape":
			foundCameraShape = true
			if row["allows_multiple"] != false {
				t.Fatalf("camera_shape must be single-valued, got %v", row["allows_multiple"])
			}
		case "connector_type":
			foundConnectorType = true
			if row["is_always_applicable"] != true {
				t.Fatalf("connector_type must always be applicable, got %v", row["is_always_applicable"])
			}
		case "moulding_type":
			foundMouldingType = true
			if row["value_type"] != "catalogue" {
				t.Fatalf("expected moulding_type catalogue type, got %v", row["value_type"])
			}
			if row["allows_multiple"] != false {
				t.Fatalf("moulding_type must be single-valued, got %v", row["allows_multiple"])
			}
		}
	}
	if !foundCalibration {
		t.Fatal("camera_calibration parameter was not returned")
	}
	if !foundCameraCount {
		t.Fatal("camera_count parameter was not returned")
	}
	if !foundMouldingType {
		t.Fatal("moulding_type parameter was not returned")
	}
	if !foundCameraShape {
		t.Fatal("camera_shape parameter was not returned")
	}
	if !foundConnectorType {
		t.Fatal("connector_type parameter was not returned")
	}

	params, err := json.Marshal(map[string]any{"from": 0, "count": 200})
	if err != nil {
		t.Fatalf("marshal parameter value collection params: %v", err)
	}
	values := c.DoJSON(
		t,
		http.MethodGet,
		"/api/glass-feature-parameter-values?params="+url.QueryEscape(string(params)),
		nil,
		http.StatusOK,
	)
	valueRows, ok := values["rows"].([]any)
	if !ok {
		t.Fatalf("expected parameter value rows, got %T", values["rows"])
	}
	foundStaticDynamic := false
	foundConnectorOriginal := false
	foundConnectorNone := false
	for _, raw := range valueRows {
		row, ok := raw.(map[string]any)
		if !ok {
			continue
		}
		if row["parameter_code"] == "camera_calibration" && row["code"] == "static_dynamic" {
			foundStaticDynamic = true
			if row["name_short"] != "стат&динам" {
				t.Fatalf("expected стат&динам short name, got %v", row["name_short"])
			}
		}
		if row["parameter_code"] == "connector_type" && row["code"] == "original" {
			foundConnectorOriginal = row["name_short"] == "оригинал"
		}
		if row["parameter_code"] == "connector_type" && row["code"] == "none" {
			foundConnectorNone = row["name_short"] == "-"
		}
	}
	if !foundStaticDynamic {
		t.Fatal("camera_calibration.static_dynamic value was not returned")
	}
	if !foundConnectorOriginal || !foundConnectorNone {
		t.Fatal("connector_type original/none values were not returned")
	}
}

func TestWindowMountingBelongsToHumiditySensor(t *testing.T) {
	c := NewClient(t)
	c.Login(t)

	productID := createProduct(t, c, "PRODUCT_HUMIDITY_MOUNT")
	productPath := fmt.Sprintf("/api/products/%d", productID)
	parameterPath := fmt.Sprintf("/api/products/%d/feature-parameters", productID)

	c.DoJSON(t, http.MethodPatch, productPath, map[string]any{
		"features": []map[string]any{
			{
				"glass_feature_code": "humidity_sensor",
				"value":              true,
			},
		},
	}, http.StatusOK)

	states := c.DoJSONArray(t, http.MethodGet, parameterPath, nil, http.StatusOK)
	mount := assertProductParameterPresent(t, states, "silkscreen_window_mount")
	assertStringArrayValue(t, mount, "applicable_feature_codes", []string{"humidity_sensor"})

	states = c.DoJSONArray(t, http.MethodPatch, parameterPath+"/silkscreen_window_mount", map[string]any{
		"catalogue_value_codes": []string{"window"},
	}, http.StatusOK)
	mount = assertProductParameterPresent(t, states, "silkscreen_window_mount")
	assertStringArrayValue(t, mount, "selected_catalogue_value_codes", []string{"window"})

	c.DoJSON(t, http.MethodPatch, productPath, map[string]any{
		"features": []map[string]any{},
	}, http.StatusOK)

	states = c.DoJSONArray(t, http.MethodGet, parameterPath, nil, http.StatusOK)
	for _, raw := range states {
		state, ok := raw.(map[string]any)
		if ok && state["code"] == "silkscreen_window_mount" {
			t.Fatalf("window mounting must be hidden without humidity_sensor: %v", states)
		}
	}

	c.DoJSON(t, http.MethodPatch, parameterPath+"/silkscreen_window_mount", map[string]any{
		"catalogue_value_codes": []string{"sensor"},
	}, http.StatusBadRequest)
}

func TestGlassFeatureParameterCatalogueCRUD(t *testing.T) {
	c := NewClient(t)
	c.Login(t)

	parameterCode := TestID("feature_parameter")
	c.DoJSON(t, http.MethodPost, "/api/glass-feature-parameters", map[string]any{
		"code":                 parameterCode,
		"name_short":           "Тест",
		"name":                 "Тестовый параметр",
		"description":          "Параметр для интеграционного теста.",
		"value_type":           "catalogue",
		"allows_multiple":      false,
		"is_always_applicable": false,
		"sort_order":           9000,
		"is_active":            true,
	}, http.StatusCreated)
	t.Cleanup(func() {
		c.DeleteIgnore(t, "/api/glass-feature-parameters/"+parameterCode)
	})

	featureCode := createGlassFeature(t, c, "FEATURE_PARAMETER_MAPPING")
	mapping := c.DoJSON(t, http.MethodPost, "/api/glass-feature-parameter-features", map[string]any{
		"parameter_code":     parameterCode,
		"glass_feature_code": featureCode,
		"is_required":        true,
	}, http.StatusCreated)
	mappingID := IntFromJSON(t, mapping, "id")
	t.Cleanup(func() {
		c.DeleteIgnore(t, fmt.Sprintf("/api/glass-feature-parameter-features/%d", mappingID))
	})

	value := c.DoJSON(t, http.MethodPost, "/api/glass-feature-parameter-values", map[string]any{
		"parameter_code": parameterCode,
		"code":           "test_value",
		"name_short":     "Т",
		"name":           "Тестовое значение",
		"description":    "Значение для интеграционного теста.",
		"sort_order":     10,
		"is_active":      true,
	}, http.StatusCreated)
	valueID := IntFromJSON(t, value, "id")
	t.Cleanup(func() {
		c.DeleteIgnore(t, fmt.Sprintf("/api/glass-feature-parameter-values/%d", valueID))
	})

	c.DoJSON(t, http.MethodPatch, fmt.Sprintf("/api/glass-feature-parameter-values/%d", valueID), map[string]any{
		"name":       "Обновлённое тестовое значение",
		"sort_order": 20,
	}, http.StatusOK)
	detail := c.DoJSON(t, http.MethodGet, fmt.Sprintf("/api/glass-feature-parameter-values/%d", valueID), nil, http.StatusOK)
	if detail["name"] != "Обновлённое тестовое значение" {
		t.Fatalf("expected updated parameter value name, got %v", detail["name"])
	}
}

func TestMouldingTypeIsSingleValued(t *testing.T) {
	c := NewClient(t)
	c.Login(t)

	productID := createProduct(t, c, "PRODUCT_MOULDING_TYPE")
	c.DoJSON(t, http.MethodPatch, fmt.Sprintf("/api/products/%d", productID), map[string]any{
		"features": []map[string]any{
			{
				"glass_feature_code": "encapsulation",
				"value":              true,
			},
		},
	}, http.StatusOK)

	path := fmt.Sprintf("/api/products/%d/feature-parameters", productID)
	states := c.DoJSONArray(t, http.MethodGet, path, nil, http.StatusOK)
	mouldingType := assertProductParameterPresent(t, states, "moulding_type")
	if mouldingType["allows_multiple"] != false {
		t.Fatalf("moulding_type must be single-valued, got %v", mouldingType["allows_multiple"])
	}

	states = c.DoJSONArray(t, http.MethodPatch, path+"/moulding_type", map[string]any{
		"catalogue_value_codes": []string{"top"},
	}, http.StatusOK)
	mouldingType = assertProductParameterPresent(t, states, "moulding_type")
	assertStringArrayValue(t, mouldingType, "selected_catalogue_value_codes", []string{"top"})

	c.DoJSON(t, http.MethodPatch, path+"/moulding_type", map[string]any{
		"catalogue_value_codes": []string{"top", "bottom"},
	}, http.StatusBadRequest)
}

func TestProductFeatureParameterWorkflow(t *testing.T) {
	c := NewClient(t)
	c.Login(t)

	productID := createProduct(t, c, "PRODUCT_FEATURE_PARAMETERS")
	c.DoJSON(t, http.MethodPatch, fmt.Sprintf("/api/products/%d", productID), map[string]any{
		"features": []map[string]any{
			{
				"glass_feature_code": "adas_camera",
				"value":              true,
			},
		},
	}, http.StatusOK)

	path := fmt.Sprintf("/api/products/%d/feature-parameters", productID)
	states := c.DoJSONArray(t, http.MethodGet, path, nil, http.StatusOK)
	assertProductParameterPresent(t, states, "camera_count")
	connector := assertProductParameterPresent(t, states, "connector_type")
	if connector["is_always_applicable"] != true {
		t.Fatalf("connector_type must always be applicable, got %v", connector["is_always_applicable"])
	}
	shape := assertProductParameterPresent(t, states, "camera_shape")
	if shape["allows_multiple"] != false {
		t.Fatalf("camera_shape must be single-valued, got %v", shape["allows_multiple"])
	}
	calibration := assertProductParameterPresent(t, states, "camera_calibration")
	if calibration["allows_multiple"] != false {
		t.Fatalf("camera_calibration must be single-valued, got %v", calibration["allows_multiple"])
	}

	states = c.DoJSONArray(t, http.MethodPatch, path+"/camera_calibration", map[string]any{
		"catalogue_value_codes": []string{"static_dynamic"},
	}, http.StatusOK)
	calibration = assertProductParameterPresent(t, states, "camera_calibration")
	assertStringArrayValue(t, calibration, "selected_catalogue_value_codes", []string{"static_dynamic"})
	if calibration["has_manual_override"] != true {
		t.Fatalf("expected manual override after calibration update, got %v", calibration["has_manual_override"])
	}

	states = c.DoJSONArray(t, http.MethodPatch, path+"/camera_shape", map[string]any{
		"catalogue_value_codes": []string{"small_trapezoid"},
	}, http.StatusOK)
	shape = assertProductParameterPresent(t, states, "camera_shape")
	assertStringArrayValue(t, shape, "selected_catalogue_value_codes", []string{"small_trapezoid"})

	c.DoJSON(t, http.MethodPatch, path+"/camera_shape", map[string]any{
		"catalogue_value_codes": []string{"small_trapezoid", "cutout"},
	}, http.StatusBadRequest)

	states = c.DoJSONArray(t, http.MethodPatch, path+"/connector_type", map[string]any{
		"catalogue_value_codes": []string{"original"},
	}, http.StatusOK)
	connector = assertProductParameterPresent(t, states, "connector_type")
	assertStringArrayValue(t, connector, "selected_catalogue_value_codes", []string{"original"})

	states = c.DoJSONArray(t, http.MethodPatch, path+"/connector_type", map[string]any{
		"catalogue_value_codes": []string{"none"},
	}, http.StatusOK)
	connector = assertProductParameterPresent(t, states, "connector_type")
	assertStringArrayValue(t, connector, "selected_catalogue_value_codes", []string{"none"})

	states = c.DoJSONArray(t, http.MethodPatch, path+"/camera_count", map[string]any{
		"integer_value": 2,
	}, http.StatusOK)
	count := assertProductParameterPresent(t, states, "camera_count")
	if IntFromJSON(t, count, "integer_value") != 2 {
		t.Fatalf("expected camera_count=2, got %v", count["integer_value"])
	}

	c.DoJSON(t, http.MethodPatch, path+"/camera_count", map[string]any{
		"integer_value": 0,
	}, http.StatusBadRequest)

	c.DoJSON(t, http.MethodPatch, path+"/camera_calibration", map[string]any{
		"catalogue_value_codes": []string{"static", "dynamic"},
	}, http.StatusBadRequest)

	states = c.DoJSONArray(t, http.MethodDelete, path+"/camera_calibration", nil, http.StatusOK)
	calibration = assertProductParameterPresent(t, states, "camera_calibration")
	assertStringArrayValue(t, calibration, "selected_catalogue_value_codes", []string{})
	if calibration["has_manual_override"] != false {
		t.Fatalf("expected calibration override reset, got %v", calibration["has_manual_override"])
	}

	c.DoJSON(t, http.MethodPatch, fmt.Sprintf("/api/products/%d", productID), map[string]any{
		"features": []map[string]any{},
	}, http.StatusOK)
	states = c.DoJSONArray(t, http.MethodGet, path, nil, http.StatusOK)
	connector = assertProductParameterPresent(t, states, "connector_type")
	assertStringArrayValue(t, connector, "selected_catalogue_value_codes", []string{"none"})
	for _, raw := range states {
		state, ok := raw.(map[string]any)
		if ok && (state["code"] == "camera_count" || state["code"] == "camera_shape") {
			t.Fatalf("camera parameters must be hidden after adas_camera is removed: %v", states)
		}
	}
	c.DoJSON(t, http.MethodPatch, path+"/camera_count", map[string]any{
		"integer_value": 1,
	}, http.StatusBadRequest)
}

func assertProductParameterPresent(
	t *testing.T,
	states []any,
	code string,
) map[string]any {
	t.Helper()
	for _, raw := range states {
		state, ok := raw.(map[string]any)
		if ok && state["code"] == code {
			return state
		}
	}
	t.Fatalf("product feature parameter %q was not returned: %v", code, states)
	return nil
}

func assertStringArrayValue(
	t *testing.T,
	value map[string]any,
	field string,
	want []string,
) {
	t.Helper()
	raw, ok := value[field].([]any)
	if !ok {
		t.Fatalf("expected %s array, got %T", field, value[field])
	}
	if len(raw) != len(want) {
		t.Fatalf("expected %s=%v, got %v", field, want, raw)
	}
	for index, expected := range want {
		if raw[index] != expected {
			t.Fatalf("expected %s[%d]=%q, got %v", field, index, expected, raw[index])
		}
	}
}
