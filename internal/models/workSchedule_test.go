package models

import (
	"encoding/json"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/dronm/modelbind"
)

func TestWorkScheduleModelInsertRequirementsAndReadonlyMetadata(t *testing.T) {
	for _, test := range []struct {
		body    string
		wantErr bool
	}{
		{body: `{"name":"офис","days":"ежедневно","start_time":"08:00","end_time":"20:00","time_zone":"GMT+5","sort_order":0,"is_active":false}`},
		{body: `{"name":"офис","days":"ежедневно","start_time":"08:00","end_time":"20:00","sort_order":0,"is_active":true}`, wantErr: true},
		{body: `{"name":"офис","days":"ежедневно","start_time":"08:00","end_time":"20:00","time_zone":"GMT+5"}`, wantErr: true},
	} {
		request := httptest.NewRequest("POST", "/work-schedules", strings.NewReader(test.body))
		request.Header.Set("Content-Type", "application/json")
		input, err := modelbind.DecodeRequestInput[*WorkSchedule](request)
		if err != nil {
			t.Fatal(err)
		}
		if err = input.Validate(true); (err != nil) != test.wantErr {
			t.Fatalf("insert required fields/zero sort/false activity: %s, %v", test.body, err)
		}
	}
	encoded, err := json.Marshal(WorkSchedule{StartTime: "08:00", EndTime: "20:00", PhoneNumber: "", Contact: ""})
	if err != nil {
		t.Fatal(err)
	}
	var fields map[string]any
	if err := json.Unmarshal(encoded, &fields); err != nil {
		t.Fatal(err)
	}
	if fields["start_time"] != "08:00" || fields["end_time"] != "20:00" || fields["phone_number"] != "" || fields["contact"] != "" {
		t.Fatalf("API contracts must contain canonical times and optional empty strings: %s", encoded)
	}
}
