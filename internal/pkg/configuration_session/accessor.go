package configuration_session

import (
	"context"
	"crypto/rand"
	"fmt"

	"github.com/Southclaws/fault"
	"gorm.io/gorm"
)

type Accessor interface {
	GetConfigurationSession(ctx context.Context, key string) (*ConfigurationSession, error)
	UpdateConfigurationSession(ctx context.Context, key string, config string) error
	CreateConfigurationSession(ctx context.Context, version int, config string, metadata string, contactID int) (string, error)
}

type accessor struct {
	db *gorm.DB
}

func (a *accessor) GetConfigurationSession(
	ctx context.Context,
	key string,
) (*ConfigurationSession, error) {
	configSession := &ConfigurationSession{}
	err := a.db.WithContext(ctx).Where(&ConfigurationSession{
		SessionKey: key,
	}).First(configSession).Error
	if err != nil {
		return nil, fault.Wrap(err)
	}
	return configSession, nil
}

func (a *accessor) UpdateConfigurationSession(
	ctx context.Context,
	key string,
	config string,
) error {
	return a.db.WithContext(ctx).Model(&ConfigurationSession{}).Where(&ConfigurationSession{
		SessionKey: key,
	}).Update("config", config).Error
}

func (a *accessor) CreateConfigurationSession(
	ctx context.Context,
	version int,
	config string,
	metadata string,
	contactID int,
) (string, error) {
	sessionKey := generateKey(16)
	if err := a.db.WithContext(ctx).Create(&ConfigurationSession{
		SessionKey: sessionKey,
		Version:    version,
		Config:     config,
		Metadata:   metadata,
		ContactID:  contactID,
	}).Error; err != nil {
		return "", fault.Wrap(err)
	}

	return sessionKey, nil
}

// generateKey generates a random 16-byte key and returns it as a hexadecimal string.
func generateKey(lengthString int) string {
	if lengthString%2 != 0 {
		panic("lengthString must be an even number")
	}

	b := make([]byte, lengthString/2)
	rand.Read(b)
	return fmt.Sprintf("%x", b)
}

func NewAccessor(db *gorm.DB) Accessor {
	return &accessor{db: db}
}
