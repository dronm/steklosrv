package models

import (
	"time"

	"github.com/dronm/modelbind"
	wmodels "github.com/dronm/webapp/models"
)

const productParserStatRelation = "public.product_parser_stats"

// ProductParserStat is an object model for insert/update and collection/detail selects.
type ProductParserStat struct {
	ID              int        `json:"id" primaryKey:"true" srvCalc:"true"`
	ParserID        string     `json:"parser_id" required:"true"`
	StartedAt       time.Time  `json:"started_at"`
	FinishedAt      *time.Time `json:"finished_at"`
	NewItems        int        `json:"new_items"`
	UpdatedItems    int        `json:"updated_items"`
	DownloadedPicts int        `json:"downloaded_picts"`
}

func (m ProductParserStat) Relation() string {
	return productParserStatRelation
}

func (m ProductParserStat) CollectionAgg() any {
	return &wmodels.TotCount{TotCount: 0}
}

// ProductParserStatKey is used for detail/update/delete WHERE clauses.
type ProductParserStatKey struct {
	ID int `json:"id" primaryKey:"true" required:"true"`
}

func (m ProductParserStatKey) Relation() string {
	return productParserStatRelation
}

type UpdateProductParserStatRequest struct {
	ID    int
	Input modelbind.ModelInput[*ProductParserStat]
}
