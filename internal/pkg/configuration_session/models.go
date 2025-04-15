package configuration_session

type ConfigurationSession struct {
	Id         int    `gorm:"primaryKey"`
	SessionKey string `json:"session_key"`
	Version    int
	Config     string
	Metadata   string
	ContactID  int `json:"contact_id"`
	UpdatedAt  int `gorm:"autoUpdateTime"`
	CreatedAt  int `json:"created_at" gorm:"autoCreateTime"`

	SessionLink *string `json:"session_link" gorm:"-"`
}
