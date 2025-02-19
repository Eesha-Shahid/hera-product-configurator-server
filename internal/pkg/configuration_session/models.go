package configuration_session

type ConfigurationSession struct {
	Id         int `gorm:"primaryKey"`
	SessionKey string
	Version    int
	Config     string
	Metadata   string
	ContactID  int
	UpdatedAt  int `gorm:"autoUpdateTime"`
	CreatedAt  int `gorm:"autoCreateTime"`
}
