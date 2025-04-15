package auth

type RoleType string

const (
	RoleAdmin       RoleType = "admin"
	RoleSalesperson RoleType = "salesperson"
)

type User struct {
	ID        string
	Name      string
	Email     string
	Password  string
	Role      RoleType
	Approved  *bool
	CreatedAt int64
	UpdatedAt int64
	DeletedAt int64
}
