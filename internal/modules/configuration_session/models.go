package configuration_session

type ConfigurationSession struct {
	Id       int
	Version  int
	Config   string
	Metadata string
}

type CreateConfigurationSession struct {
	Config   string
	Metadata string
}

type Contact struct {
	Name  string
	Email string
	Phone string
}
