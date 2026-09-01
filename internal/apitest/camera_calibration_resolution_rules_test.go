//go:build integration

package apitest

import (
	"net/http"
	"strings"
	"testing"
)

func TestCameraCalibrationValuesImported(t *testing.T) {
	c := NewClient(t)
	c.Login(t)

	rows := fetchCollectionRows(t, c, "/api/glass-feature-parameter-values", 200)
	expectedShortNames := map[string]string{
		"static":         "стат",
		"dynamic":        "динам",
		"static_dynamic": "стат&динам",
		"kafas":          "KAFAS",
		"afl":            "AFL",
		"afl_plus":       "AFL+",
		"ils":            "ILS",
		"digital":        "Digital",
		"matrix":         "Matrix",
		"pdls":           "PDLS",
		"afs":            "AFS",
		"iq":             "IQ",
		"tss":            "TSS",
		"lss":            "LSS",
		"eyesight":       "EyeSight",
		"not_required":   "-",
		"required":       "+",
		"unknown":        "???",
	}
	found := make(map[string]map[string]any, len(expectedShortNames))

	for _, rawRow := range rows {
		row, ok := rawRow.(map[string]any)
		if !ok || row["parameter_code"] != "camera_calibration" {
			continue
		}
		code, _ := row["code"].(string)
		if _, required := expectedShortNames[code]; required {
			found[code] = row
		}
	}

	for code, shortName := range expectedShortNames {
		row, ok := found[code]
		if !ok {
			t.Fatalf("camera_calibration value %q was not returned", code)
		}
		if row["name_short"] != shortName {
			t.Fatalf("camera_calibration %q name_short = %v, want %q", code, row["name_short"], shortName)
		}
		description, _ := row["description"].(string)
		if strings.TrimSpace(description) == "" {
			t.Fatalf("camera_calibration %q has empty description", code)
		}
	}

	if description, _ := found["matrix"]["description"].(string); !strings.Contains(description, "Matrix LED") {
		t.Fatalf("Matrix description = %q", description)
	}
	if description, _ := found["static"]["description"].(string); !strings.Contains(description, "ADAS") {
		t.Fatalf("static description = %q", description)
	}
}

func TestCameraCalibrationResolutionRuleInitialValues(t *testing.T) {
	c := NewClient(t)
	c.Login(t)

	rows := fetchCollectionRows(t, c, "/api/camera-calibration-resolution-rules", 100)
	if len(rows) < 25 {
		t.Fatalf("camera calibration rule count = %d, want at least 25 imported rules", len(rows))
	}

	var genericDynamicFound bool
	var bmwKAFASFound bool
	var subaruEyeSightFound bool
	var cupraMatrixFound bool

	for _, rawRow := range rows {
		row, ok := rawRow.(map[string]any)
		if !ok {
			continue
		}
		substring, _ := row["agc_calibration_substring"].(string)
		calibrationDescr := referenceDescr(row["calibration_value"])

		if substring == "динамическая калибровка" && row["vehicle_brand_id"] == nil && strings.Contains(calibrationDescr, "динам") {
			genericDynamicFound = true
		}
		if substring == "динамическая калибровка" && row["vehicle_brand_id"] != nil && strings.Contains(calibrationDescr, "KAFAS") {
			bmwKAFASFound = true
		}
		if substring == "требуется калибровка камеры" && strings.EqualFold(stringValue(row["vehicle_brand_name"]), "Subaru") && strings.Contains(calibrationDescr, "EyeSight") {
			subaruEyeSightFound = true
		}
		if substring == "стационарная калибровка" && strings.EqualFold(stringValue(row["vehicle_brand_name"]), "Cupra") && strings.Contains(calibrationDescr, "Matrix") {
			cupraMatrixFound = true
		}
	}

	if !genericDynamicFound {
		t.Fatal("generic dynamic calibration rule was not returned")
	}
	if !bmwKAFASFound {
		t.Fatal("BMW KAFAS calibration rule was not returned")
	}
	if !subaruEyeSightFound {
		t.Fatal("Subaru EyeSight calibration rule was not returned")
	}
	if !cupraMatrixFound {
		t.Fatal("Cupra Matrix calibration rule was not returned")
	}
}

func TestCameraCalibrationResolutionRuleCRUD(t *testing.T) {
	c := NewClient(t)
	c.Login(t)

	calibrationValueID := cameraCalibrationValueID(t, c, "static")

	RunGeneratedKeyCRUD(t, c, GeneratedKeyCRUDCase{
		Name:     "camera calibration resolution rule",
		BasePath: "/api/camera-calibration-resolution-rules",
		CreateBody: map[string]any{
			"calibration_value_id":      calibrationValueID,
			"vehicle_brand_id":          nil,
			"agc_calibration_substring": TestID("CALIBRATION_MATCH"),
			"priority":                  90,
			"is_active":                 true,
		},
		UpdateBody: map[string]any{
			"priority":  110,
			"is_active": false,
		},
		KeyFromBody: IDKey,
		CheckUpdated: func(t *testing.T, detail map[string]any) {
			t.Helper()
			if IntFromJSON(t, detail, "priority") != 110 {
				t.Fatalf("priority = %v, want 110", detail["priority"])
			}
			if active, _ := detail["is_active"].(bool); active {
				t.Fatalf("is_active = %v, want false", detail["is_active"])
			}
		},
	})
}

func TestCameraCalibrationResolutionRuleRejectsOtherParameterValue(t *testing.T) {
	c := NewClient(t)
	c.Login(t)

	rows := fetchCollectionRows(t, c, "/api/glass-feature-parameter-values", 200)
	var otherValueID int
	for _, rawRow := range rows {
		row, ok := rawRow.(map[string]any)
		if !ok || row["parameter_code"] == "camera_calibration" {
			continue
		}
		otherValueID = IntFromJSON(t, row, "id")
		break
	}
	if otherValueID == 0 {
		t.Fatal("could not find a non-camera feature parameter value")
	}

	c.DoJSON(
		t,
		http.MethodPost,
		"/api/camera-calibration-resolution-rules",
		map[string]any{
			"calibration_value_id":      otherValueID,
			"agc_calibration_substring": TestID("INVALID_CALIBRATION_VALUE"),
			"priority":                  100,
			"is_active":                 true,
		},
		http.StatusBadRequest,
	)
}

func TestCameraCalibrationResolutionRuleListRequiresPermissionProtectedRoute(t *testing.T) {
	c := NewClient(t)
	c.Login(t)

	c.DoJSON(
		t,
		http.MethodGet,
		"/api/camera-calibration-resolution-rules",
		nil,
		http.StatusOK,
	)
}

func cameraCalibrationValueID(t *testing.T, c *Client, code string) int {
	t.Helper()

	rows := fetchCollectionRows(t, c, "/api/glass-feature-parameter-values", 200)
	for _, rawRow := range rows {
		row, ok := rawRow.(map[string]any)
		if !ok {
			continue
		}
		if row["parameter_code"] == "camera_calibration" && row["code"] == code {
			return IntFromJSON(t, row, "id")
		}
	}

	t.Fatalf("camera_calibration value %q was not found", code)
	return 0
}

func referenceDescr(raw any) string {
	ref, ok := raw.(map[string]any)
	if !ok {
		return ""
	}
	descr, _ := ref["descr"].(string)
	return descr
}

func stringValue(value any) string {
	result, _ := value.(string)
	return result
}
