package configuration_session

import (
	"context"
	"fmt"
	"net/url"

	"github.com/Southclaws/fault"
	"github.com/Southclaws/fault/fctx"
	"github.com/shopxr-lib/hera-product-configurator-server/internal/pkg/client"
	"github.com/shopxr-lib/hera-product-configurator-server/internal/pkg/configuration_session"
	"github.com/shopxr-lib/hera-product-configurator-server/internal/pkg/contact"
	"github.com/shopxr-lib/hera-product-configurator-server/internal/pkg/sendgrid"
	"github.com/shopxr-lib/hera-product-configurator-server/lib/config"
	"github.com/shopxr-lib/hera-product-configurator-server/lib/errors"
	"github.com/shopxr-lib/hera-product-configurator-server/lib/httputil"
)

type Module interface {
	GetConfigurationSession(ctx context.Context, sessionKey string) (*ConfigurationSession, error)
	UpdateConfigurationSession(ctx context.Context, sessionKey string, config string) error
	CreateConfigurationSession(ctx context.Context, createConfigData CreateConfigurationSession, contactData Contact, clientID int) error
}

type module struct {
	accessor        configuration_session.Accessor
	contactAccessor contact.Accessor
	sendgridManager sendgrid.Manager
	clientAccessor  client.Accessor
}

func (m *module) GetConfigurationSession(ctx context.Context, sessionKey string) (*ConfigurationSession, error) {
	cs, err := m.accessor.GetConfigurationSession(ctx, sessionKey)
	if err != nil {
		return nil, fault.Wrap(err)
	}

	return &ConfigurationSession{
		Id:      cs.Id,
		Version: cs.Version,
		Config:  cs.Config,
	}, nil
}

func (m *module) UpdateConfigurationSession(ctx context.Context, sessionKey string, config string) error {
	return m.accessor.UpdateConfigurationSession(ctx, sessionKey, config)
}

func (m *module) CreateConfigurationSession(ctx context.Context, createConfigData CreateConfigurationSession, contactData Contact, clientID int) error {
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
	sessionKey, err := m.accessor.CreateConfigurationSession(ctx, version, createConfigData.Config, contactID)
	if err != nil {
		return fault.Wrap(err)
	}
	sessionLink := buildSessionLink(sessionKey)

	if err := m.sendgridManager.SendSavedConfiguration(ctx, &sendgrid.SendParam{
		From: sendgrid.DefaultSender,
		To: sendgrid.Address{
			Name:  contactData.Name,
			Email: contactData.Email,
		},
		Subject: fmt.Sprintf("Your design has been been successfully saved [%s]", sessionKey),
		Data: map[string]string{
			"session_link": sessionLink,
			"contact_name": contactData.Name,
		},
	}); err != nil {
		ec := fctx.Unwrap(err)
		httputil.LoggerFromContext(ctx).Warn(fmt.Sprintf("failed to send email user: %v, %v", err, ec))
	}

	client, err := m.clientAccessor.GetClient(ctx, clientID)
	if err != nil {
		return fault.Wrap(err)
	}

	if err := m.sendgridManager.SendContactDetails(ctx, &sendgrid.SendParam{
		From: sendgrid.DefaultSender,
		To: sendgrid.Address{
			Name:  client.Name,
			Email: client.ContactEmail,
		},
		Subject: "Potential Client Saved a Design - Contact Details & Design Link",
		Data: map[string]string{
			"session_link":  sessionLink,
			"contact_name":  contactData.Name,
			"contact_email": contactData.Email,
			"contact_phone": contactData.Phone,
		},
	}); err != nil {
		ec := fctx.Unwrap(err)
		httputil.LoggerFromContext(ctx).Warn(fmt.Sprintf("failed to send email to client: %v, %v", err, ec))
	}

	return nil
}

func buildSessionLink(sessionKey string) string {
	baseUrl := config.GetConfiguratorUrl()
	u, err := url.Parse(baseUrl)
	if err != nil {
		return ""
	}
	q := u.Query()
	q.Set("session_key", sessionKey)
	u.RawQuery = q.Encode()
	return u.String()
}

func NewModule(
	accessor configuration_session.Accessor,
	contactAccessor contact.Accessor,
	clientAccessor client.Accessor,
	sendgridManager sendgrid.Manager,
) Module {
	return &module{
		accessor:        accessor,
		contactAccessor: contactAccessor,
		clientAccessor:  clientAccessor,
		sendgridManager: sendgridManager,
	}
}
