package models

import (
	"time"

	wmodels "github.com/dronm/webapp/models"
)

const workScheduleRelation = "public.work_schedules"
const workScheduleListRelation = "public.work_schedules_list"

// WorkSchedule is one office, warehouse, or logistics contact shown on site cards.
// Times remain local HH:MM values; TimeZone is an editable display caption.
type WorkSchedule struct {
	ID          int       `json:"id" primaryKey:"true" srvCalc:"true"`
	Name        string    `json:"name" required:"true" maxLen:"250"`
	Days        string    `json:"days" required:"true" maxLen:"100"`
	StartTime   string    `json:"start_time" required:"true" maxLen:"5"`
	EndTime     string    `json:"end_time" required:"true" maxLen:"5"`
	TimeZone    string    `json:"time_zone" required:"true" maxLen:"100"`
	City        string    `json:"city" maxLen:"250"`
	Address     string    `json:"address" maxLen:"1024"`
	PhoneNumber string    `json:"phone_number" maxLen:"100"`
	Contact     string    `json:"contact" maxLen:"1024"`
	SortOrder   int       `json:"sort_order" required:"true"`
	IsActive    bool      `json:"is_active" required:"true"`
	CreatedAt   time.Time `json:"created_at" srvCalc:"true"`
	UpdatedAt   time.Time `json:"updated_at" srvCalc:"true"`
}

func (m WorkSchedule) Relation() string {
	return workScheduleRelation
}

type WorkScheduleList struct {
	ID           int       `json:"id" primaryKey:"true" srvCalc:"true"`
	Name         string    `json:"name"`
	Days         string    `json:"days"`
	StartTime    string    `json:"start_time"`
	EndTime      string    `json:"end_time"`
	TimeZone     string    `json:"time_zone"`
	City         string    `json:"city"`
	Address      string    `json:"address"`
	PhoneNumber  string    `json:"phone_number"`
	Contact      string    `json:"contact"`
	SortOrder    int       `json:"sort_order"`
	IsActive     bool      `json:"is_active"`
	CreatedAt    time.Time `json:"created_at"`
	UpdatedAt    time.Time `json:"updated_at"`
	SearchColumn string    `json:"-" f:"search_column"`
}

func (m WorkScheduleList) Relation() string {
	return workScheduleListRelation
}

func (m WorkScheduleList) CollectionAgg() any {
	return &wmodels.TotCount{TotCount: 0}
}

type WorkScheduleKey struct {
	ID int `json:"id" primaryKey:"true" required:"true"`
}

func (m WorkScheduleKey) Relation() string {
	return workScheduleRelation
}
