package models

import (
	"time"

	"github.com/dronm/modelbind"
	wmodels "github.com/dronm/webapp/models"
)

const cardBlockRelation = "public.card_blocks"
const cardBlockListRelation = "public.card_blocks_list"

// CardBlock is a reusable semantic section of a generated card.
type CardBlock struct {
	ID          int       `json:"id" primaryKey:"true" srvCalc:"true"`
	Code        string    `json:"code" required:"true"`
	Name        string    `json:"name" required:"true"`
	Description string    `json:"description"`
	IsActive    bool      `json:"is_active" required:"true"`
	CreatedAt   time.Time `json:"created_at"`
	UpdatedAt   time.Time `json:"updated_at"`
}

func (m CardBlock) Relation() string {
	return cardBlockRelation
}

type CardBlockList struct {
	ID           int       `json:"id" primaryKey:"true" srvCalc:"true"`
	Code         string    `json:"code"`
	Name         string    `json:"name"`
	Description  string    `json:"description"`
	IsActive     bool      `json:"is_active"`
	CreatedAt    time.Time `json:"created_at"`
	UpdatedAt    time.Time `json:"updated_at"`
	SearchColumn string    `json:"-" f:"search_column"`
}

func (m CardBlockList) Relation() string {
	return cardBlockListRelation
}

func (m CardBlockList) CollectionAgg() any {
	return &wmodels.TotCount{TotCount: 0}
}

type CardBlockKey struct {
	ID int `json:"id" primaryKey:"true" required:"true"`
}

func (m CardBlockKey) Relation() string {
	return cardBlockRelation
}

type UpdateCardBlockRequest struct {
	ID    int
	Input modelbind.ModelInput[*CardBlock]
}
