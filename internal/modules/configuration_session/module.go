package configuration_session

import (
	"context"

	"github.com/Southclaws/fault"
	"github.com/shopxr-lib/hera-product-configurator-server/internal/pkg/configuration_session"
)

type Module interface {
	GetConfigurationSession(ctx context.Context, sessionKey string, productSetID int) (*ConfigurationSession, error)
}

type module struct {
	accessor configuration_session.Accessor
}

func (m *module) GetConfigurationSession(ctx context.Context, sessionKey string, productSetID int) (*ConfigurationSession, error) {
	cs, err := m.accessor.GetConfigurationSession(ctx, sessionKey, productSetID)
	if err != nil {
		return nil, fault.Wrap(err)
	}

	return &ConfigurationSession{
		Id:      cs.Id,
		Version: cs.Version,
		Config:  cs.Config,
	}, nil
}

func NewModule(accessor configuration_session.Accessor) Module {
	return &module{
		accessor: accessor,
	}
}
