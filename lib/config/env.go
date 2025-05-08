package config

import (
	"os"
	"strconv"
	"time"
)

func GetConfiguratorUrl() string {
	return os.Getenv("CONFIGURATOR_URL")
}

func GetSendgridApiKey() string {
	return os.Getenv("SENDGRID_API_KEY")
}

func GetJwtSecret() []byte {
	return []byte(os.Getenv("JWT_SECRET"))
}

func GetJwtExpiry() time.Duration {
	expiryStr := os.Getenv("JWT_EXPIRY")
	expiry, err := strconv.Atoi(expiryStr)
	if err != nil {
		return time.Hour
	}
	return time.Duration(expiry) * time.Minute
}

func GetRespondApiUrl() string {
	return os.Getenv("RESPOND_API_URL")
}

func GetRespondApiKey() string {
	return os.Getenv("RESPOND_API_KEY")
}
