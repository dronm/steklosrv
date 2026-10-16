package services

import (
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/dronm/modelbind"
	modelpg "github.com/dronm/modelbind/pg"
	"github.com/dronm/steklomarket/internal/models"
)

func decodeWorkScheduleTestInput(t *testing.T, body string) modelbind.ModelInput[*models.WorkSchedule] {
	t.Helper()
	request := httptest.NewRequest("PATCH", "/work-schedules/1", strings.NewReader(body))
	request.Header.Set("Content-Type", "application/json")
	input, err := modelbind.DecodeRequestInput[*models.WorkSchedule](request)
	if err != nil {
		t.Fatal(err)
	}
	return input
}

func TestWorkSchedulePartialUpdatesPreserveOmittedFields(t *testing.T) {
	input := decodeWorkScheduleTestInput(t, `{"contact":"", "is_active":false}`)
	if err := input.Validate(false); err != nil {
		t.Fatal(err)
	}
	if err := normalizeAndValidateWorkSchedule(&input, false); err != nil {
		t.Fatalf("clearing optional text/deactivating must allow omitted required fields: %v", err)
	}
	if input.IsPresent("name") || input.IsPresent("start_time") || !input.IsPresent("contact") || input.Model.IsActive {
		t.Fatalf("partial update presence or explicit false lost: %+v", input)
	}
	input = decodeWorkScheduleTestInput(t, `{"start_time":"22:00","end_time":"06:00"}`)
	if err := normalizeAndValidateWorkSchedule(&input, false); err != nil {
		t.Fatalf("overnight local hours must remain editable: %v", err)
	}
}

func TestWorkScheduleValidatesSuppliedRequiredFieldsAndCanonicalTimes(t *testing.T) {
	for _, body := range []string{
		`{"name":" \n "}`, `{"days":"\t"}`, `{"time_zone":" "}`,
		`{"start_time":""}`, `{"end_time":""}`,
		`{"start_time":"9:00"}`, `{"start_time":"24:00"}`, `{"end_time":"12:60"}`,
		`{"start_time":"09:00:00"}`, `{"end_time":"2026-10-14T17:00:00Z"}`,
		`{"sort_order":-1}`,
	} {
		t.Run(body, func(t *testing.T) {
			input := decodeWorkScheduleTestInput(t, body)
			if err := normalizeAndValidateWorkSchedule(&input, false); err == nil {
				t.Fatalf("invalid supplied values accepted: %s", body)
			}
		})
	}
	for _, body := range []string{`{"start_time":"00:00","end_time":"23:59"}`, `{"start_time":"09:00","end_time":"09:00"}`} {
		input := decodeWorkScheduleTestInput(t, body)
		if err := normalizeAndValidateWorkSchedule(&input, false); err != nil {
			t.Fatalf("valid canonical times rejected: %s, %v", body, err)
		}
	}
}

func TestWorkSchedulePreservesWorkbookPlaceholdersAndLocalCaptions(t *testing.T) {
	input := decodeWorkScheduleTestInput(t, `{"name":"  склад (AGC)  ","days":" будни ","start_time":"09:00","end_time":"17:00","time_zone":" GMT+5 ","city":" г. Екатеринбург ","address":"ул. ???, дом. ???, офис ???","phone_number":"+79?????????","contact":" Дмитрий ","sort_order":20,"is_active":true}`)
	if err := normalizeAndValidateWorkSchedule(&input, true); err != nil {
		t.Fatal(err)
	}
	if input.Model.Name != "склад (AGC)" || input.Model.TimeZone != "GMT+5" || input.Model.Contact != "Дмитрий" || input.Model.PhoneNumber != "+79?????????" || input.Model.Address != "ул. ???, дом. ???, офис ???" {
		t.Fatalf("normalization must not invent contacts or convert local hours: %+v", input.Model)
	}
}

func TestWorkScheduleTextLimitsUseUnicodeCharacters(t *testing.T) {
	for _, count := range []int{250, 251} {
		input := decodeWorkScheduleTestInput(t, `{"name":"`+strings.Repeat("Я", count)+`"}`)
		if err := normalizeAndValidateWorkSchedule(&input, false); (err != nil) != (count == 251) {
			t.Fatalf("name length %d must agree with PostgreSQL varchar limit: %v", count, err)
		}
	}
	if err := normalizeAndValidateWorkSchedule(nil, true); err == nil {
		t.Fatal("nil input must fail")
	}
	empty := modelbind.ModelInput[*models.WorkSchedule]{}
	if err := normalizeAndValidateWorkSchedule(&empty, false); err == nil {
		t.Fatal("nil model must fail")
	}
}

func TestWorkScheduleUpdateKeepsURLKeyAndServerTimestampsAuthoritative(t *testing.T) {
	input := decodeWorkScheduleTestInput(t, `{"id":999,"address":"Updated address","created_at":"2001-01-01T00:00:00Z","updated_at":"2001-01-01T00:00:00Z"}`)
	writable, err := prepareWorkScheduleUpdate(input)
	if err != nil {
		t.Fatal(err)
	}
	if !input.IsPresent("id") || !input.IsPresent("created_at") || !input.IsPresent("updated_at") {
		t.Fatal("sanitizing persistence must not mutate the request's presence metadata")
	}
	update := modelpg.NewPgUpdate(writable.Model)
	if err := writable.BindUpdate(models.WorkScheduleKey{ID: 2}, update); err != nil {
		t.Fatal(err)
	}
	params := []any{}
	query, err := update.BuildSQL(&params)
	if err != nil {
		t.Fatal(err)
	}
	assignments := strings.Split(query, " WHERE ")[0]
	if update.AssignerLen() != 1 || strings.Contains(assignments, "created_at") || strings.Contains(assignments, "updated_at") || len(params) != 2 || params[0] != "Updated address" || params[1] != 2 {
		t.Fatalf("readonly values leaked into SQL assignments or the URL key changed: %s, %+v", query, params)
	}
	// Direct service callers may pass an untracked ModelInput; all writable
	// fields must stay present while readonly fields remain excluded.
	model := &models.WorkSchedule{ID: 999, Name: "office", Days: "daily", StartTime: "08:00", EndTime: "20:00", TimeZone: "GMT+5", CreatedAt: time.Now(), UpdatedAt: time.Now()}
	writable, err = prepareWorkScheduleUpdate(modelbind.ModelInput[*models.WorkSchedule]{Model: model})
	if err != nil || writable.IsPresent("id") || writable.IsPresent("created_at") || writable.IsPresent("updated_at") || !writable.IsPresent("name") || !writable.IsPresent("is_active") {
		t.Fatalf("untracked inputs must preserve writable field presence: %+v, %v", writable, err)
	}
	readonlyOnly := decodeWorkScheduleTestInput(t, `{"id":999,"created_at":"2001-01-01T00:00:00Z"}`)
	if _, err := prepareWorkScheduleUpdate(readonlyOnly); err == nil {
		t.Fatal("readonly-only edits must return a bad request instead of issuing an empty UPDATE")
	}
}
