package models

import (
	"time"

	"github.com/dronm/modelbind"
	wmodels "github.com/dronm/webapp/models"
)

const productParserRelation = "public.product_parsers"

type ProductParserSchedule struct {
	StartIntervalSec int    `json:"start_interval_sec"` //
	StartFixTime     string `json:"start_fix_time"`     // db interval 22:00:00 executed once in interval, then sleep
}

// ProductParser is an object model for insert/update and collection/detail selects.
type ProductParser struct {
	ID        string                `json:"id" primaryKey:"true"`
	UpdatedAt time.Time             `json:"updated_at"`
	Schedule  ProductParserSchedule `json:"schedule" required:"true"`
	Active    bool                  `json:"active"`
}

func (m ProductParser) Relation() string {
	return productParserRelation
}

func (m ProductParser) CollectionAgg() any {
	return &wmodels.TotCount{TotCount: 0}
}

// ProductParserKey is used for detail/update/delete WHERE clauses.
type ProductParserKey struct {
	ID string `json:"id" primaryKey:"true" required:"true"`
}

func (m ProductParserKey) Relation() string {
	return productParserRelation
}

type UpdateProductParserRequest struct {
	ID    string
	Input modelbind.ModelInput[*ProductParser]
}
