package configuration_session

type ConfigurationSession struct {
	Id      int
	Version int
	Config  string
}

type CreateConfigurationSession struct {
	ProductSetID int
	Config       string
}

type Contact struct {
	Name  string
	Email string
	Phone string
}
