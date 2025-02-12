package configuration_session

import "encoding/json"

type ConfigurationSession struct {
	Id           int `gorm:"primaryKey"`
	ProductSetID int
	SessionKey   string
	Version      int
	Config       string
	ContactID    int
	UpdatedAt    int `gorm:"autoUpdateTime"`
	CreatedAt    int `gorm:"autoCreateTime"`
}

type ConfigurationSessionConfig struct {
	FurnitureMap map[string]any `json:"furnitureMap"`
	ChoiceMap    map[string]any `json:"choiceMap"`
}

func (c ConfigurationSession) GetConfig() *ConfigurationSessionConfig {
	cfg := &ConfigurationSessionConfig{}

	if err := json.Unmarshal([]byte(c.Config), cfg); err != nil {
		return cfg
	}

	return cfg
}
