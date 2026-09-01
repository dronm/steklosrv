package models

import (
	"time"

	wmodels "github.com/dronm/webapp/models"
)

const cardTemplateBlockRelation = "public.card_template_blocks"
const cardTemplateBlockListRelation = "public.card_template_blocks_list"

// CardTemplateBlock places one reusable block into a template output field.
type CardTemplateBlock struct {
	CardTemplateID  int       `json:"card_template_id" primaryKey:"true" required:"true"`
	CardBlockID     int       `json:"card_block_id" primaryKey:"true" required:"true"`
	OutputField     string    `json:"output_field" required:"true"`
	SortOrder       int       `json:"sort_order" required:"true"`
	SeparatorBefore string    `json:"separator_before"`
	CreatedAt       time.Time `json:"created_at"`
	UpdatedAt       time.Time `json:"updated_at"`
}

func (m CardTemplateBlock) Relation() string {
	return cardTemplateBlockRelation
}

type CardTemplateBlockList struct {
	CardTemplateID  int       `json:"card_template_id" primaryKey:"true"`
	CardBlockID     int       `json:"card_block_id" primaryKey:"true"`
	CardTemplate    Ref       `json:"card_template"`
	CardBlock       Ref       `json:"card_block"`
	OutputField     string    `json:"output_field"`
	SortOrder       int       `json:"sort_order"`
	SeparatorBefore string    `json:"separator_before"`
	CreatedAt       time.Time `json:"created_at"`
	UpdatedAt       time.Time `json:"updated_at"`
	SearchColumn    string    `json:"-" f:"search_column"`
}

func (m CardTemplateBlockList) Relation() string {
	return cardTemplateBlockListRelation
}

func (m CardTemplateBlockList) CollectionAgg() any {
	return &wmodels.TotCount{TotCount: 0}
}

type CardTemplateBlockKey struct {
	CardTemplateID int `json:"card_template_id" primaryKey:"true" required:"true"`
	CardBlockID    int `json:"card_block_id" primaryKey:"true" required:"true"`
}

func (m CardTemplateBlockKey) Relation() string {
	return cardTemplateBlockRelation
}
