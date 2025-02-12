package contact

type Contact struct {
	ID        int
	Name      string
	Email     string
	Phone     string
	CreatedAt int `gorm:"autoCreateTime"`
	UpdatedAt int `gorm:"autoUpdateTime"`
}

type CreateContact struct {
	Name  string
	Email string
	Phone string
}
