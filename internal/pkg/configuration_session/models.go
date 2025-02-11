package configuration_session

type ConfigurationSession struct {
	Id           int
	ProductSetID int
	SessionKey   string
	Version      int
	Config       string
	UpdatedAt    int
	CreatedAt    int
}
