package services

import (
	"context"
	"fmt"
	"sort"
	"strings"
	"time"

	"github.com/dronm/ds/v4"
	"github.com/dronm/steklomarket/internal/models"
)

type siteCardContactContent struct {
	Text        string
	Status      string
	Messages    []string
	Diagnostics []models.SiteCardDiagnostic
}

// Contacts are global catalogue content, read once from the same snapshot as
// the Photos variants and repeated once per card, regardless of product offers.
func loadSiteCardContacts(ctx context.Context, tx ds.Tx) (*siteCardContactContent, error) {
	rows, err := tx.Query(ctx, `
		SELECT id, name, days, start_time, end_time, time_zone, city, address,
			phone_number, contact, sort_order, is_active
		FROM public.work_schedules
		WHERE is_active
		ORDER BY sort_order, id
	`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	schedules := make([]models.WorkSchedule, 0)
	for rows.Next() {
		var schedule models.WorkSchedule
		if err := rows.Scan(&schedule.ID, &schedule.Name, &schedule.Days, &schedule.StartTime,
			&schedule.EndTime, &schedule.TimeZone, &schedule.City, &schedule.Address,
			&schedule.PhoneNumber, &schedule.Contact, &schedule.SortOrder, &schedule.IsActive); err != nil {
			return nil, err
		}
		schedules = append(schedules, schedule)
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}
	return buildSiteCardContactContent(schedules), nil
}

func buildSiteCardContactContent(schedules []models.WorkSchedule) *siteCardContactContent {
	result := &siteCardContactContent{Status: "missing_source", Messages: []string{}, Diagnostics: []models.SiteCardDiagnostic{}}
	ordered := make([]models.WorkSchedule, 0, len(schedules))
	for _, schedule := range schedules {
		if schedule.IsActive {
			ordered = append(ordered, schedule)
		}
	}
	sort.SliceStable(ordered, func(left, right int) bool {
		if ordered[left].SortOrder == ordered[right].SortOrder {
			return ordered[left].ID < ordered[right].ID
		}
		return ordered[left].SortOrder < ordered[right].SortOrder
	})
	if len(ordered) == 0 {
		message := "Нет активных записей в справочнике «Контакты и график работы»."
		result.Messages = append(result.Messages, message)
		result.Diagnostics = append(result.Diagnostics, models.SiteCardDiagnostic{Code: "work_schedules_missing", Message: message})
		return result
	}
	result.Status = "ready"
	blocks := make([]string, 0, len(ordered))
	for _, schedule := range ordered {
		issues := make([]string, 0)
		field := func(label, value string, required bool) string {
			value = strings.Join(strings.Fields(value), " ")
			if strings.ContainsAny(value, "?？") {
				issues = append(issues, fmt.Sprintf("«%s» содержит незаполненный образец", label))
				return ""
			}
			if value == "" && required {
				issues = append(issues, fmt.Sprintf("не заполнено «%s»", label))
			}
			return value
		}
		name := field("Наименование", schedule.Name, true)
		days := field("Дни работы", schedule.Days, true)
		start := field("Начало работы", schedule.StartTime, true)
		end := field("Окончание работы", schedule.EndTime, true)
		zone := field("Часовой пояс", schedule.TimeZone, true)
		city := field("Город", schedule.City, false)
		address := field("Адрес", schedule.Address, false)
		phone := field("Телефон", schedule.PhoneNumber, false)
		contact := field("Контактное лицо", schedule.Contact, false)
		clock := func(label, value string) string {
			if value == "" {
				return ""
			}
			parsed, err := time.Parse("15:04", value)
			if err != nil {
				issues = append(issues, fmt.Sprintf("«%s» должно быть в формате ЧЧ:ММ", label))
				return ""
			}
			return parsed.Format("15:04")
		}
		start, end = clock("Начало работы", start), clock("Окончание работы", end)
		lines := make([]string, 0, 5)
		if name != "" {
			lines = append(lines, name)
		}
		hours := make([]string, 0, 2)
		if days != "" {
			hours = append(hours, days)
		}
		if start != "" && end != "" {
			hours = append(hours, start+"–"+end)
		}
		if len(hours) > 0 {
			line := "График: " + strings.Join(hours, ", ")
			if zone != "" {
				line += " (" + zone + ")"
			}
			lines = append(lines, line)
		} else if zone != "" {
			lines = append(lines, "Часовой пояс: "+zone)
		}
		location := make([]string, 0, 2)
		for _, value := range []string{city, address} {
			if value != "" {
				location = append(location, value)
			}
		}
		if len(location) > 0 {
			lines = append(lines, "Адрес: "+strings.Join(location, ", "))
		}
		if phone != "" {
			lines = append(lines, "Телефон: "+phone)
		}
		if contact != "" {
			lines = append(lines, "Контактное лицо: "+contact)
		}
		if len(lines) > 0 {
			blocks = append(blocks, strings.Join(lines, "\n"))
		}
		if len(issues) > 0 {
			result.Status = "needs_review"
			message := fmt.Sprintf("График № %d: %s. Эти значения не включены в текст карточки.", schedule.ID, strings.Join(issues, "; "))
			result.Messages = append(result.Messages, message)
			result.Diagnostics = append(result.Diagnostics, models.SiteCardDiagnostic{Code: "work_schedule_incomplete", Message: message})
		}
	}
	result.Text = strings.Join(blocks, "\n\n")
	return result
}
