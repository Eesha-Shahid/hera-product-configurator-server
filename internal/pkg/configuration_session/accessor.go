package configuration_session

import (
	"context"

	"github.com/Southclaws/fault"
	"gorm.io/gorm"
)

type Accessor interface {
	GetConfigurationSession(ctx context.Context, key string, productSetID int) (*ConfigurationSession, error)
	UpdateConfigurationSession(ctx context.Context, key string, productSetID int, config string) error
}

type accessor struct {
	db *gorm.DB
}

func (a *accessor) GetConfigurationSession(
	ctx context.Context,
	key string,
	productSetID int,
) (*ConfigurationSession, error) {
	configSession := &ConfigurationSession{}
	err := a.db.WithContext(ctx).Where(&ConfigurationSession{
		SessionKey:   key,
		ProductSetID: productSetID,
	}).First(configSession).Error
	if err != nil {
		return nil, fault.Wrap(err)
	}
	return configSession, nil
}

func (a *accessor) UpdateConfigurationSession(
	ctx context.Context,
	key string,
	productSetID int,
	config string,
) error {
	return a.db.WithContext(ctx).Model(&ConfigurationSession{}).Where(&ConfigurationSession{
		SessionKey:   key,
		ProductSetID: productSetID,
	}).Update("config", config).Error
}

func NewAccessor(db *gorm.DB) Accessor {
	return &accessor{db: db}
}
