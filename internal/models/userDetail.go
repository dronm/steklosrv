package models

const userDetailRelation = "public.users_detail"

type UserDetail struct {
	ID     int    `json:"id" primaryKey:"true"`
	Name   string `json:"name" required:"true" maxLen:"100"`
	RoleID RoleID `json:"role_id" enum:"role_id"`
}

func (m UserDetail) Relation() string {
	return userDetailRelation
}
