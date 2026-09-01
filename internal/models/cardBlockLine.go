package models

import (
	"time"

	"github.com/dronm/modelbind"
	wmodels "github.com/dronm/webapp/models"
)

const cardBlockLineRelation = "public.card_block_lines"
const cardBlockLineListRelation = "public.card_block_lines_list"

// CardBlockLine is one ordered static, conditional, or Go-rendered card line.
type CardBlockLine struct {
	ID             int            `json:"id" primaryKey:"true" srvCalc:"true"`
	CardBlockID    int            `json:"card_block_id" required:"true"`
	Code           string         `json:"code" required:"true"`
	Name           string         `json:"name" required:"true"`
	SortOrder      int            `json:"sort_order" required:"true"`
	TextTemplate   string         `json:"text_template"`
	RendererCode   *string        `json:"renderer_code"`
	Condition      map[string]any `json:"condition" required:"true"`
	Params         map[string]any `json:"params" required:"true"`
	SelectionGroup *string        `json:"selection_group"`
	Priority       int            `json:"priority" required:"true"`
	IsActive       bool           `json:"is_active" required:"true"`
	CreatedAt      time.Time      `json:"created_at"`
	UpdatedAt      time.Time      `json:"updated_at"`
}

func (m CardBlockLine) Relation() string {
	return cardBlockLineRelation
}

type CardBlockLineList struct {
	ID             int            `json:"id" primaryKey:"true" srvCalc:"true"`
	CardBlockID    int            `json:"card_block_id"`
	CardBlock      Ref            `json:"card_block"`
	Code           string         `json:"code"`
	Name           string         `json:"name"`
	SortOrder      int            `json:"sort_order"`
	TextTemplate   string         `json:"text_template"`
	RendererCode   *string        `json:"renderer_code"`
	Condition      map[string]any `json:"condition"`
	Params         map[string]any `json:"params"`
	SelectionGroup *string        `json:"selection_group"`
	Priority       int            `json:"priority"`
	IsActive       bool           `json:"is_active"`
	CreatedAt      time.Time      `json:"created_at"`
	UpdatedAt      time.Time      `json:"updated_at"`
	SearchColumn   string         `json:"-" f:"search_column"`
}

func (m CardBlockLineList) Relation() string {
	return cardBlockLineListRelation
}

func (m CardBlockLineList) CollectionAgg() any {
	return &wmodels.TotCount{TotCount: 0}
}

type CardBlockLineKey struct {
	ID int `json:"id" primaryKey:"true" required:"true"`
}

func (m CardBlockLineKey) Relation() string {
	return cardBlockLineRelation
}

type UpdateCardBlockLineRequest struct {
	ID    int
	Input modelbind.ModelInput[*CardBlockLine]
}
