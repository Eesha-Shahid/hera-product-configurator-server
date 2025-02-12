package configuration_session

import (
	"context"

	"github.com/Southclaws/fault"
	"github.com/shopxr-lib/hera-product-configurator-server/internal/pkg/configuration_session"
	"github.com/shopxr-lib/hera-product-configurator-server/internal/pkg/contact"
	"github.com/shopxr-lib/hera-product-configurator-server/lib/errors"
	"github.com/shopxr-lib/hera-product-configurator-server/lib/httputil"
)

type Module interface {
	GetConfigurationSession(ctx context.Context, sessionKey string, productSetID int) (*ConfigurationSession, error)
	UpdateConfigurationSession(ctx context.Context, sessionKey string, productSetID int, config string) error
	CreateConfigurationSession(ctx context.Context, createConfigData CreateConfigurationSession, contactData Contact) error
}

type module struct {
	accessor        configuration_session.Accessor
	contactAccessor contact.Accessor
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

func (m *module) UpdateConfigurationSession(ctx context.Context, sessionKey string, productSetID int, config string) error {
	return m.accessor.UpdateConfigurationSession(ctx, sessionKey, productSetID, config)
}

func (m *module) CreateConfigurationSession(ctx context.Context, createConfigData CreateConfigurationSession, contactData Contact) error {
	contactID := 0

	existingContact, err := m.contactAccessor.GetContact(ctx, contactData.Email, contactData.Phone)
	if err != nil {
		if errors.IsErrRecordNotFound(err) {
			newContactID, err := m.contactAccessor.CreateContact(ctx, contact.CreateContact{
				Name:  contactData.Name,
				Email: contactData.Email,
				Phone: contactData.Phone,
			})
			if err != nil {
				return fault.Wrap(err)
			}
			contactID = newContactID
		} else {
			return fault.Wrap(err)
		}
	}
	if existingContact != nil {
		contactID = existingContact.ID
	}

	version := httputil.VersionFromContext(ctx)
	return m.accessor.CreateConfigurationSession(ctx, createConfigData.ProductSetID, version, createConfigData.Config, contactID)
}

func NewModule(accessor configuration_session.Accessor, contactAccessor contact.Accessor) Module {
	return &module{
		accessor:        accessor,
		contactAccessor: contactAccessor,
	}
}
