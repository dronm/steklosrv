package models

import (
	"github.com/dronm/modelbind"
	wmodels "github.com/dronm/webapp/models"
)

const userRelation = "public.users"

// User is an object model for insert/update and collection/detail selects.
type User struct {
	ID     int    `json:"id" primaryKey:"true" srvCalc:"true"`
	Name   string `json:"name" required:"true" maxLen:"100"`
	RoleID RoleID `json:"role_id" enum:"role_id"`
	Pwd    string `json:"pwd" required:"true"`
}

func (m User) Relation() string {
	return userRelation
}

func (m User) CollectionAgg() any {
	return &wmodels.TotCount{TotCount: 0}
}

// UserKey is used for detail/update/delete WHERE clauses.
type UserKey struct {
	ID int `json:"id" primaryKey:"true" required:"true"`
}

func (m UserKey) Relation() string {
	return userRelation
}

type UpdateUserRequest struct {
	ID    int
	Input modelbind.ModelInput[*User]
}
