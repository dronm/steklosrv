package services

import (
	"context"
	"errors"
	"fmt"
	"regexp"
	"strings"
	"unicode/utf8"

	"github.com/dronm/ds/v4"
	"github.com/dronm/modelbind"
	"github.com/dronm/modelbind/types"
	"github.com/dronm/session"
	"github.com/dronm/steklomarket/internal/apperrors"
	"github.com/dronm/steklomarket/internal/models"
	"github.com/dronm/webapp"
	wmodels "github.com/dronm/webapp/models"
)

type WorkScheduleService struct {
	DB      ds.Provider
	Session session.Session
	QueryID string
}

func NewWorkScheduleService(ctx webapp.ServiceContext) any {
	return &WorkScheduleService{DB: ctx.DB, Session: ctx.Session, QueryID: ctx.QueryID}
}

func RegisterWorkScheduleService() {
	webapp.MustRegisterService("WorkSchedule", &WorkScheduleService{}, NewWorkScheduleService, webapp.WithCRUDNotifications())
}

func (s *WorkScheduleService) Create(ctx context.Context, input modelbind.ModelInput[*models.WorkSchedule]) (map[string]any, error) {
	if err := s.requireReady(); err != nil {
		return nil, err
	}
	if err := normalizeAndValidateWorkSchedule(&input, true); err != nil {
		return nil, err
	}
	result, err := webapp.InsertModelInput(ctx, s.DB, input, nil)
	if err != nil {
		return nil, fmt.Errorf("insert work schedule: %w", err)
	}
	return result, nil
}

func (s *WorkScheduleService) Update(ctx context.Context, input webapp.UpdateByKeysInput[*models.WorkScheduleKey, *models.WorkSchedule]) (wmodels.RowsAffectedResponse, error) {
	if err := s.requireReady(); err != nil {
		return wmodels.RowsAffectedResponse{}, err
	}
	if input.Keys == nil || input.Keys.ID <= 0 {
		return wmodels.RowsAffectedResponse{}, webapp.BadRequest("work schedule id is required", nil)
	}
	if err := normalizeAndValidateWorkSchedule(&input.Input, false); err != nil {
		return wmodels.RowsAffectedResponse{}, err
	}
	writableInput, err := prepareWorkScheduleUpdate(input.Input)
	if err != nil {
		return wmodels.RowsAffectedResponse{}, err
	}
	rowsAffected, err := webapp.UpdateModelInput(ctx, s.DB, input.Keys, writableInput, nil)
	if err != nil {
		return wmodels.RowsAffectedResponse{}, fmt.Errorf("update work schedule %d: %w", input.Keys.ID, err)
	}
	if rowsAffected == 0 {
		return wmodels.RowsAffectedResponse{}, webapp.NotFound("work schedule not found", map[string]any{"id": input.Keys.ID})
	}
	return wmodels.RowsAffectedResponse{RowsAffected: rowsAffected}, nil
}

func (s *WorkScheduleService) Delete(ctx context.Context, id int) (wmodels.RowsAffectedResponse, error) {
	if err := s.requireReady(); err != nil {
		return wmodels.RowsAffectedResponse{}, err
	}
	if id <= 0 {
		return wmodels.RowsAffectedResponse{}, webapp.BadRequest("work schedule id is required", nil)
	}
	rowsAffected, err := webapp.DeleteModel(ctx, s.DB, []types.DBModel{models.WorkScheduleKey{ID: id}}, nil)
	if err != nil {
		return wmodels.RowsAffectedResponse{}, fmt.Errorf("delete work schedule %d: %w", id, err)
	}
	if rowsAffected == 0 {
		return wmodels.RowsAffectedResponse{}, webapp.NotFound("work schedule not found", map[string]any{"id": id})
	}
	return wmodels.RowsAffectedResponse{RowsAffected: rowsAffected}, nil
}

func (s *WorkScheduleService) Detail(ctx context.Context, id int) (*models.WorkSchedule, error) {
	if err := s.requireReady(); err != nil {
		return nil, err
	}
	if id <= 0 {
		return nil, webapp.BadRequest("work schedule id is required", nil)
	}
	result, err := webapp.FetchModel(ctx, s.DB, models.WorkScheduleKey{ID: id}, &models.WorkSchedule{})
	if err != nil {
		if errors.Is(err, ds.ErrNoRows) {
			return nil, webapp.NotFound("work schedule not found", map[string]any{"id": id})
		}
		return nil, fmt.Errorf("fetch work schedule %d: %w", id, err)
	}
	return result, nil
}

func (s *WorkScheduleService) List(ctx context.Context, params modelbind.CollectionParams) (wmodels.CollectionResponse[*models.WorkScheduleList], error) {
	if err := s.requireReady(); err != nil {
		return wmodels.CollectionResponse[*models.WorkScheduleList]{}, err
	}
	if len(params.Sorter) == 0 {
		params.Sorter = []modelbind.CollectionSorter{{Field: "sort_order", Direct: modelbind.SortParAsc}, {Field: "id", Direct: modelbind.SortParAsc}}
	}
	rows, total, err := webapp.FetchCollectionModel(ctx, s.DB, &models.WorkScheduleList{}, params)
	if err != nil {
		return wmodels.CollectionResponse[*models.WorkScheduleList]{}, fmt.Errorf("fetch work schedule collection: %w", err)
	}
	return wmodels.CollectionResponse[*models.WorkScheduleList]{Rows: rows, Agg: total}, nil
}

var workScheduleTimePattern = regexp.MustCompile(`^([01][0-9]|2[0-3]):[0-5][0-9]$`)

// The update binder does not exclude srvCalc fields. Strip them explicitly so
// the URL key and database timestamps remain authoritative even if sent by a client.
func prepareWorkScheduleUpdate(input modelbind.ModelInput[*models.WorkSchedule]) (modelbind.ModelInput[*models.WorkSchedule], error) {
	input.AbsentFields = input.AbsentFields.Clone()
	for _, field := range []string{"id", "created_at", "updated_at"} {
		input.AbsentFields.SetAbsent(field)
	}
	for _, field := range []string{"name", "days", "start_time", "end_time", "time_zone", "city", "address", "phone_number", "contact", "sort_order", "is_active"} {
		if input.IsPresent(field) {
			return input, nil
		}
	}
	return input, webapp.BadRequest("at least one editable work schedule field is required", nil)
}

// Partial updates validate only supplied fields and preserve omitted values.
func normalizeAndValidateWorkSchedule(input *modelbind.ModelInput[*models.WorkSchedule], forInsert bool) error {
	if input == nil || input.Model == nil {
		return webapp.BadRequest("work schedule input is required", nil)
	}
	m := input.Model
	fields := []struct {
		name     string
		value    *string
		required bool
		maxLen   int
	}{
		{"name", &m.Name, true, 250},
		{"days", &m.Days, true, 100},
		{"start_time", &m.StartTime, true, 5},
		{"end_time", &m.EndTime, true, 5},
		{"time_zone", &m.TimeZone, true, 100},
		{"city", &m.City, false, 250},
		{"address", &m.Address, false, 1024},
		{"phone_number", &m.PhoneNumber, false, 100},
		{"contact", &m.Contact, false, 1024},
	}
	for _, field := range fields {
		if !forInsert && !input.IsPresent(field.name) {
			continue
		}
		*field.value = strings.TrimSpace(*field.value)
		if field.required && *field.value == "" {
			return webapp.BadRequest(field.name+" is required", map[string]any{"field": field.name})
		}
		if utf8.RuneCountInString(*field.value) > field.maxLen {
			return webapp.BadRequest(field.name+" is too long", map[string]any{"field": field.name, "max_length": field.maxLen})
		}
		if (field.name == "start_time" || field.name == "end_time") && !workScheduleTimePattern.MatchString(*field.value) {
			return webapp.BadRequest(field.name+" must use HH:MM format", map[string]any{"field": field.name})
		}
	}
	if (forInsert || input.IsPresent("sort_order")) && m.SortOrder < 0 {
		return webapp.BadRequest("sort_order must not be negative", map[string]any{"field": "sort_order"})
	}
	return nil
}

func (s *WorkScheduleService) requireReady() error {
	if s.Session == nil {
		return apperrors.SessionRequired()
	}
	if s.DB == nil {
		return webapp.Internal("database is not initialized", nil)
	}
	return nil
}
