package models

import (
	"github.com/dronm/modelbind"
	wmodels "github.com/dronm/webapp/models"
)

const glassMountTypeRelation = "public.glass_mount_types"

// GlassMountType is an editable reference catalogue entry.
type GlassMountType struct {
	Code string `json:"code" primaryKey:"true" required:"true"`
	Name string `json:"name" required:"true"`
}

func (m GlassMountType) Relation() string {
	return glassMountTypeRelation
}

func (m GlassMountType) CollectionAgg() any {
	return &wmodels.TotCount{TotCount: 0}
}

// GlassMountTypeKey is used for detail/update/delete WHERE clauses.
type GlassMountTypeKey struct {
	Code string `json:"code" primaryKey:"true" required:"true"`
}

func (m GlassMountTypeKey) Relation() string {
	return glassMountTypeRelation
}

type UpdateGlassMountTypeRequest struct {
	Code  string
	Input modelbind.ModelInput[*GlassMountType]
}
