package models

import (
	"github.com/dronm/modelbind"
	wmodels "github.com/dronm/webapp/models"
)

const countryRelation = "public.countries"

// Country is an editable reference catalogue entry.
type Country struct {
	ID   int    `json:"id" primaryKey:"true" srvCalc:"true"`
	Name string `json:"name" required:"true"`
}

func (m Country) Relation() string {
	return countryRelation
}

func (m Country) CollectionAgg() any {
	return &wmodels.TotCount{TotCount: 0}
}

// CountryKey is used for detail/update/delete WHERE clauses.
type CountryKey struct {
	ID int `json:"id" primaryKey:"true" required:"true"`
}

func (m CountryKey) Relation() string {
	return countryRelation
}

type UpdateCountryRequest struct {
	ID    int
	Input modelbind.ModelInput[*Country]
}
