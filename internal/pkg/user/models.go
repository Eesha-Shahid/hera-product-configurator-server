package user

import "github.com/google/uuid"

type RoleType string

const (
	RoleAdmin       RoleType = "admin"
	RoleSalesperson RoleType = "salesperson"
)

type User struct {
	ID        uuid.UUID `json:"id"`
	Name      string    `json:"name"`
	Email     string    `json:"email"`
	Password  string    `json:"password"`
	Role      RoleType  `json:"role"`
	Approved  *bool     `json:"approved"`
	CreatedAt int64     `json:"created_at"`
	UpdatedAt int64     `json:"updated_at"`
	DeletedAt int64     `json:"deleted_at"`
}

type UserFilters struct {
	Search   *string
	Approved *bool
	Deleted  *bool
}
