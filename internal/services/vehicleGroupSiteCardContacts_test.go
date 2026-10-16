package services

import (
	"encoding/json"
	"strings"
	"testing"

	"github.com/dronm/steklomarket/internal/models"
)

func TestSiteCardContactsPreserveLocalHoursAndOptionalDetails(t *testing.T) {
	content := buildSiteCardContactContent([]models.WorkSchedule{{
		ID: 1, Name: "Офис", Days: "ПН–ПТ", StartTime: "09:00", EndTime: "18:30", TimeZone: "GMT+5",
		City: "Екатеринбург", Address: "ул. Ленина, дом 1", PhoneNumber: "+7 (922) 123-45-67", Contact: "Дмитрий", IsActive: true,
	}})
	want := "Офис\nГрафик: ПН–ПТ, 09:00–18:30 (GMT+5)\nАдрес: Екатеринбург, ул. Ленина, дом 1\nТелефон: +7 (922) 123-45-67\nКонтактное лицо: Дмитрий"
	if content.Status != "ready" || content.Text != want || len(content.Diagnostics)+len(content.Messages) != 0 {
		t.Fatalf("content = %#v, want %q", content, want)
	}
	minimal := buildSiteCardContactContent([]models.WorkSchedule{{
		ID: 2, Name: "Поддержка", Days: "Ежедневно", StartTime: "23:00", EndTime: "06:00", TimeZone: "GMT+3", IsActive: true,
	}})
	if minimal.Status != "ready" || minimal.Text != "Поддержка\nГрафик: Ежедневно, 23:00–06:00 (GMT+3)" {
		t.Fatalf("optional values or overnight local interval changed: %#v", minimal)
	}
}

func TestSiteCardContactsOrderActiveRowsWithoutChangingInput(t *testing.T) {
	rows := []models.WorkSchedule{
		{ID: 4, Name: "Последний", Days: "ПН–ПТ", StartTime: "10:00", EndTime: "19:00", TimeZone: "GMT+3", SortOrder: 20, IsActive: true},
		{ID: 3, Name: "Второй", Days: "ПН–ПТ", StartTime: "10:00", EndTime: "19:00", TimeZone: "GMT+3", SortOrder: 10, IsActive: true},
		{ID: 2, Name: "Первый", Days: "ПН–ПТ", StartTime: "10:00", EndTime: "19:00", TimeZone: "GMT+3", SortOrder: 10, IsActive: true},
		{ID: 1, Name: "Выключенный", Days: "ПН–ПТ", StartTime: "10:00", EndTime: "19:00", TimeZone: "GMT+3", IsActive: false},
	}
	content := buildSiteCardContactContent(rows)
	if content.Status != "ready" || !strings.HasPrefix(content.Text, "Первый\n") || strings.Index(content.Text, "Второй") >= strings.Index(content.Text, "Последний") || strings.Contains(content.Text, "Выключенный") || rows[0].ID != 4 {
		t.Fatalf("sort/activity or input mutation error: %#v", content)
	}
}

func TestSiteCardContactsOmitPlaceholdersAndReportRequiredData(t *testing.T) {
	content := buildSiteCardContactContent([]models.WorkSchedule{{
		ID: 7, Name: "Офис", Days: "ПН–ПТ", StartTime: "09:00", EndTime: "18:00", TimeZone: "GMT+5",
		City: "Екатеринбург", Address: "ул. ???, дом.???, офис???", PhoneNumber: "+79?????", Contact: "Дмитрий", IsActive: true,
	}, {
		ID: 8, Name: "Склад", Days: " ", StartTime: "25:00", EndTime: "16:00", TimeZone: "GMT+3", City: "Москва", Address: "дом ？", IsActive: true,
	}})
	if content.Status != "needs_review" || len(content.Diagnostics) != 2 || strings.ContainsAny(content.Text, "?？") || strings.Contains(content.Text, "25:00") || strings.Contains(content.Text, "Телефон:") {
		t.Fatalf("placeholder escaped or required field lost its review state: %#v", content)
	}
	for _, expected := range []string{"09:00–18:00 (GMT+5)", "Адрес: Екатеринбург", "Контактное лицо: Дмитрий", "График № 7", "График № 8"} {
		if !strings.Contains(content.Text+strings.Join(content.Messages, "\n"), expected) {
			t.Fatalf("expected %q in %#v", expected, content)
		}
	}
}

func TestSiteCardContactsEmptyCatalogueAndClockNormalization(t *testing.T) {
	for _, rows := range [][]models.WorkSchedule{nil, {{ID: 1, Name: "Выключенный", IsActive: false}}} {
		content := buildSiteCardContactContent(rows)
		if content.Text != "" || content.Status != "missing_source" || len(content.Diagnostics) != 1 || content.Diagnostics[0].Code != "work_schedules_missing" {
			t.Fatalf("empty catalogue = %#v", content)
		}
	}
	content := buildSiteCardContactContent([]models.WorkSchedule{{ID: 9, Name: "  Офис\nМосква ", Days: " ПН–ПТ ", StartTime: "9:00", EndTime: "18:00", TimeZone: " GMT+3 ", IsActive: true}})
	if content.Status != "ready" || content.Text != "Офис Москва\nГрафик: ПН–ПТ, 09:00–18:00 (GMT+3)" {
		t.Fatalf("clock and whitespace normalization = %#v", content)
	}
}

func TestSiteCardContactsAreSharedOncePerVariantAndOverrideOfferTemplateBlocks(t *testing.T) {
	contacts := buildSiteCardContactContent([]models.WorkSchedule{{ID: 1, Name: "Офис", Days: "ПН–ПТ", StartTime: "09:00", EndTime: "18:00", TimeZone: "GMT+5", IsActive: true}})
	photos := &siteCardPhotoSnapshot{Contacts: contacts, Vehicle: map[int]map[string]models.SiteCardImage{}, Common: map[string]models.SiteCardImage{}, Group: map[string]models.SiteCardImage{}, Certificates: map[int]models.SiteCardImage{}}
	offers := []models.SiteCardOffer{
		{BindingID: 5, ProductID: 7, Texts: []models.SiteCardOfferText{{CardTemplateID: 10, Blocks: []models.SiteCardTextBlock{{Code: "site_contacts_schedule", OutputField: "description", Text: "Legacy per-product contacts must not override catalogue"}}}}},
		{BindingID: 6, ProductID: 8},
	}
	for _, variantID := range []int{41, 42} {
		count := 0
		for _, section := range buildSiteCardSections(variantID, offers, photos) {
			if section.Code != "contacts_schedule" {
				continue
			}
			count++
			if section.Source != "work_schedules" || section.Status != "ready" || section.Text != contacts.Text || len(section.TextVariants) != 0 || section.WorksheetCell != "BE401" {
				t.Fatalf("shared contact content = %#v", section)
			}
			encoded, err := json.Marshal(section)
			if err != nil || !strings.Contains(string(encoded), `"text":"Офис`) || strings.Contains(string(encoded), "Legacy") {
				t.Fatalf("common text contract = %s, %v", encoded, err)
			}
		}
		if count != 1 {
			t.Fatalf("variant %d has %d contacts sections", variantID, count)
		}
	}
	encoded, err := json.Marshal(models.SiteCardSection{})
	if err != nil || strings.Contains(string(encoded), `"text"`) {
		t.Fatalf("empty common text must remain optional: %s, %v", encoded, err)
	}
}
