package config

import "os"

func GetConfiguratorUrl() string {
	return os.Getenv("CONFIGURATOR_URL")
}

func GetSendgridApiKey() string {
	return os.Getenv("SENDGRID_API_KEY")
}
