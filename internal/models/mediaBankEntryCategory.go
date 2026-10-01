package models

import (
	"github.com/dronm/modelbind"
	wmodels "github.com/dronm/webapp/models"
)

const mediaBankEntryCategoryRelation = "public.media_bank_entry_categories"

// MediaBankEntryCategory is an editable reference catalogue entry.
type MediaBankEntryCategory struct {
	ID   int    `json:"id" primaryKey:"true" srvCalc:"true"`
	Code string `json:"code" required:"true"`
	Name string `json:"name" required:"true"`
}

func (m MediaBankEntryCategory) Relation() string {
	return mediaBankEntryCategoryRelation
}

func (m MediaBankEntryCategory) CollectionAgg() any {
	return &wmodels.TotCount{TotCount: 0}
}

// MediaBankEntryCategoryKey is used for detail/update/delete WHERE clauses.
type MediaBankEntryCategoryKey struct {
	ID int `json:"id" primaryKey:"true" required:"true"`
}

func (m MediaBankEntryCategoryKey) Relation() string {
	return mediaBankEntryCategoryRelation
}

type UpdateMediaBankEntryCategoryRequest struct {
	ID    int
	Input modelbind.ModelInput[*MediaBankEntryCategory]
}
