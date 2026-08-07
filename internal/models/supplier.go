package models

import (
	"github.com/dronm/modelbind"
	wmodels "github.com/dronm/webapp/models"
)

const supplierRelation = "public.suppliers"

// Supplier is an editable reference catalogue entry.
type Supplier struct {
	ID   int    `json:"id" primaryKey:"true" srvCalc:"true"`
	Name string `json:"name" required:"true"`
}

func (m Supplier) Relation() string {
	return supplierRelation
}

func (m Supplier) CollectionAgg() any {
	return &wmodels.TotCount{TotCount: 0}
}

// SupplierKey is used for detail/update/delete WHERE clauses.
type SupplierKey struct {
	ID int `json:"id" primaryKey:"true" required:"true"`
}

func (m SupplierKey) Relation() string {
	return supplierRelation
}

type UpdateSupplierRequest struct {
	ID    int
	Input modelbind.ModelInput[*Supplier]
}
