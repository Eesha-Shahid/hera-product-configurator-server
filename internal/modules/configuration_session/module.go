package configuration_session

import (
	"context"
	"encoding/json"

	"errors"
	"fmt"
	"strings"

	"github.com/Southclaws/fault"
	"github.com/Southclaws/fault/fctx"

	"github.com/shopxr-lib/hera-product-configurator-server/internal/pkg/client"
	"github.com/shopxr-lib/hera-product-configurator-server/internal/pkg/configuration_session"
	"github.com/shopxr-lib/hera-product-configurator-server/internal/pkg/contact"
	"github.com/shopxr-lib/hera-product-configurator-server/internal/pkg/resend"
	"github.com/shopxr-lib/hera-product-configurator-server/internal/pkg/respond_io"
	"github.com/shopxr-lib/hera-product-configurator-server/internal/pkg/user"
	errorUtil "github.com/shopxr-lib/hera-product-configurator-server/lib/errors"
	"github.com/shopxr-lib/hera-product-configurator-server/lib/httputil"
	"github.com/shopxr-lib/hera-product-configurator-server/lib/util"
	"golang.org/x/sync/errgroup"
)

type Module interface {
	GetConfigurationSession(ctx context.Context, sessionKey string) (*ConfigurationSession, error)
	UpdateConfigurationSession(ctx context.Context, sessionKey string, config string) error
	CreateConfigurationSession(ctx context.Context, createConfigData CreateConfigurationSession, contactData Contact, clientID int) error
}

type module struct {
	accessor         configuration_session.Accessor
	contactAccessor  contact.Accessor
	resendManager    resend.Manager
	clientAccessor   client.Accessor
	userAccessor     user.Accessor
	respondIOManager respond_io.Manager
}

func (m *module) GetConfigurationSession(ctx context.Context, sessionKey string) (*ConfigurationSession, error) {
	cs, err := m.accessor.GetByKey(ctx, sessionKey)
	if err != nil {
		return nil, fault.Wrap(err)
	}

	return &ConfigurationSession{
		Id:       cs.Id,
		Version:  cs.Version,
		Config:   cs.Config,
		Metadata: cs.Metadata,
	}, nil
}

func (m *module) GetAllConfigurationSessions(ctx context.Context) ([]*ConfigurationSession, error) {
	sessions, err := m.accessor.GetAll(ctx)
	if err != nil {
		return nil, fault.Wrap(err)
	}

	mappedSessions := make([]*ConfigurationSession, len(sessions))
	for i, session := range sessions {
		mappedSessions[i] = &ConfigurationSession{
			Id:       session.Id,
			Version:  session.Version,
			Config:   session.Config,
			Metadata: session.Metadata,
		}
	}

	return mappedSessions, nil
}

func (m *module) UpdateConfigurationSession(ctx context.Context, sessionKey string, config string) error {
	return m.accessor.Update(ctx, sessionKey, config)
}

func (m *module) CreateConfigurationSession(ctx context.Context, createConfigData CreateConfigurationSession, contactData Contact, clientID int) error {
	contactID := 0
	existingContact, err := m.contactAccessor.GetByKeys(ctx, contactData.Email, contactData.Phone)
	if err != nil {
		if errorUtil.IsErrRecordNotFound(err) {
			newContactID, err := m.contactAccessor.Create(ctx, contact.CreateContact{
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

	var (
		respondContact  bool
		appointmentMade bool
	)

	// Check or create Respond.io contact
	phoneContact, err := m.respondIOManager.GetContactByKey(ctx, "phone", contactData.Phone)
	if err == nil {
		respondContact = true
		for _, tag := range phoneContact.Tags {
			if tag == "Appointment" {
				appointmentMade = true
				break
			}
		}

	} else {
		firstName, lastName := "", ""
		if parts := strings.Fields(contactData.Name); len(parts) > 0 {
			firstName = parts[0]
			if len(parts) > 1 {
				lastName = strings.Join(parts[1:], " ")
			}
		}

		errRespond := m.respondIOManager.CreateContact(ctx, respond_io.RespondContact{
			FirstName: firstName,
			LastName:  lastName,
			Email:     contactData.Email,
			Phone:     contactData.Phone,
		})
		if errRespond != nil {
			// A Respond.io outage must not stop the shopper from saving their
			// design: log it and skip the WhatsApp messages for this lead.
			httputil.LoggerFromContext(ctx).Warn(fmt.Sprintf("failed to create respond.io contact: %v", errRespond))
		} else {
			respondContact = true
		}
	}

	version := httputil.VersionFromContext(ctx)
	sessionKey, err := m.accessor.Create(ctx, version, createConfigData.Config, createConfigData.Metadata, contactID)
	if err != nil {
		return fault.Wrap(err)
	}
	sessionLink := util.BuildSessionLink(sessionKey)

	client, err := m.clientAccessor.GetClient(ctx, clientID)
	if err != nil {
		if errorUtil.IsErrRecordNotFound(err) {
			return fault.Wrap(errors.New("client does not exist"))
		}
		return fault.Wrap(err)
	}

	g, groupCtx := errgroup.WithContext(ctx)

	// -------------- Send Email to Lead -------------
	g.Go(func() error {
		if err := m.resendManager.SendSavedConfiguration(groupCtx, &resend.SendParam{
			From: resend.Address{Name: client.Name, Email: client.SupportEmail},
			To:   resend.Address{Name: contactData.Name, Email: contactData.Email},
			Subject: fmt.Sprintf(
				"%s | Your design has been successfully saved [%s]",
				client.Name, sessionKey,
			),
			Data: map[string]any{
				"SessionLink": sessionLink,
				"ContactName": contactData.Name,
				"ProductName": "Vanity Cabinet Set",
			},
		}); err != nil {
			ec := fctx.Unwrap(err)
			httputil.LoggerFromContext(groupCtx).Warn(fmt.Sprintf("failed to send email user: %v, %v", err, ec))
		}

		return nil
	})

	// ------------- Send Email to Client ------------
	g.Go(func() error {
		metadata := &Metadata{}
		if createConfigData.Metadata != "" {
			if err := json.Unmarshal([]byte(createConfigData.Metadata), metadata); err != nil {
				httputil.LoggerFromContext(groupCtx).Warn(fmt.Sprintf("failed to unmarshal metadata: %v", err))
			}
		}
		includeInstallation := false
		for feeType, include := range metadata.FeeMap {
			if feeType == installationFee && include {
				includeInstallation = true
				break
			}
		}

		if err := m.resendManager.SendContactDetails(ctx, &resend.SendParam{
			From: resend.DefaultSender,
			To: resend.Address{
				Name:  client.Name,
				Email: client.ContactEmail,
			},
			Subject: "Potential Client Saved a Design - Contact Details & Design Link",
			Data: map[string]any{
				"SessionLink":         sessionLink,
				"ContactName":         contactData.Name,
				"ContactEmail":        contactData.Email,
				"ContactPhone":        contactData.Phone,
				"IncludeInstallation": includeInstallation,
			},
		}); err != nil {
			ec := fctx.Unwrap(err)
			httputil.LoggerFromContext(ctx).Warn(fmt.Sprintf("failed to send email to client: %v, %v", err, ec))
		}
		return nil
	})

	// -------- Send WhatsApp message to Lead --------
	g.Go(func() error {
		if !respondContact {
			return nil
		}

		productName := "Vanity Cabinet Set"
		if err := m.respondIOManager.SendSavedConfiguration(groupCtx, respond_io.SavedConfigPayload{
			Name:        contactData.Name,
			Phone:       contactData.Phone,
			ProductName: productName,
			SessionLink: sessionLink,
		}); err != nil {
			httputil.LoggerFromContext(groupCtx).Warn(fmt.Sprintf("failed to send design link over whatsapp: %v", err))
		}

		if !appointmentMade {
			if err := m.respondIOManager.SendAppointmentLink(groupCtx, contactData.Phone); err != nil {
				httputil.LoggerFromContext(groupCtx).Warn(fmt.Sprintf("failed to send appointment link over whatsapp: %v", err))
			}
		}
		return nil
	})

	if err := g.Wait(); err != nil {
		return fault.Wrap(err)
	}

	return nil
}

func NewModule(
	accessor configuration_session.Accessor,
	contactAccessor contact.Accessor,
	clientAccessor client.Accessor,
	resendManager resend.Manager,
	userAccessor user.Accessor,
	respondIOManager respond_io.Manager,
) Module {
	return &module{
		accessor:         accessor,
		contactAccessor:  contactAccessor,
		clientAccessor:   clientAccessor,
		resendManager:    resendManager,
		userAccessor:     userAccessor,
		respondIOManager: respondIOManager,
	}
}
