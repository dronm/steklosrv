package models

import (
	"github.com/dronm/modelbind"
	wmodels "github.com/dronm/webapp/models"
)

const mediaSetRelation = "public.media_sets"

type MediaSet struct {
	ID          int    `json:"id" primaryKey:"true" srvCalc:"true"`
	Name        string `json:"name" required:"true"`
	Description string `json:"description"`
	IsActive    bool   `json:"is_active" required:"true"`
}

func (m MediaSet) Relation() string {
	return mediaSetRelation
}

func (m MediaSet) CollectionAgg() any {
	return &wmodels.TotCount{TotCount: 0}
}

type MediaSetKey struct {
	ID int `json:"id" primaryKey:"true" required:"true"`
}

func (m MediaSetKey) Relation() string {
	return mediaSetRelation
}

type UpdateMediaSetRequest struct {
	ID    int
	Input modelbind.ModelInput[*MediaSet]
}
