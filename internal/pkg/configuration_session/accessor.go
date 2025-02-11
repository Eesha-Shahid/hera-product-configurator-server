package configuration_session

import (
	"context"

	"github.com/Southclaws/fault"
	"gorm.io/gorm"
)

type Accessor interface {
	GetConfigurationSession(ctx context.Context, key string, productSetID int) (*ConfigurationSession, error)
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

func NewAccessor(db *gorm.DB) Accessor {
	return &accessor{db: db}
}
