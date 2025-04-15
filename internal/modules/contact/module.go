package contact

import (
	"context"
	"errors"

	"github.com/Southclaws/fault"
	"github.com/shopxr-lib/hera-product-configurator-server/internal/middleware"
	"github.com/shopxr-lib/hera-product-configurator-server/internal/pkg/configuration_session"
	"github.com/shopxr-lib/hera-product-configurator-server/internal/pkg/contact"
	"github.com/shopxr-lib/hera-product-configurator-server/internal/pkg/user"
	"github.com/shopxr-lib/hera-product-configurator-server/lib/util"
)

type Module interface {
	GetContacts(ctx context.Context, pagination util.Pagination, filters contact.ContactFilters) ([]*contact.Contact, int, error)
	UpdateContact(ctx context.Context, contactDetail contact.Contact) (*contact.Contact, error)
}

type module struct {
	accessor              contact.Accessor
	userAccessor          user.Accessor
	configurationAccessor configuration_session.Accessor
}

func NewModule(
	accessor contact.Accessor,
	userAccessor user.Accessor,
	configurationAccessor configuration_session.Accessor,
) Module {
	return &module{
		accessor:              accessor,
		userAccessor:          userAccessor,
		configurationAccessor: configurationAccessor,
	}
}

func (m *module) GetContacts(ctx context.Context, pagination util.Pagination, filters contact.ContactFilters) ([]*contact.Contact, int, error) {
	userCtx, ok := middleware.UserFromContext(ctx)
	if !ok {
		err := errors.New("user not authenticated")
		return nil, 0, fault.Wrap(err)
	}

	salespersonEmail := (*string)(nil)
	if userCtx.Role == string(user.RoleSalesperson) {
		salespersonEmail = &userCtx.Email
	}
	contacts, totalPages, err := m.accessor.Get(ctx, salespersonEmail, pagination, filters)

	for _, contact := range contacts {
		for _, session := range contact.ConfigurationSessions {
			link := util.BuildSessionLink(session.SessionKey)
			session.SessionLink = &link
		}
	}

	if err != nil {
		return nil, 0, fault.Wrap(err)
	}

	return contacts, totalPages, nil
}

func (m *module) UpdateContact(ctx context.Context, contactDetail contact.Contact) (*contact.Contact, error) {
	if _, err := m.accessor.GetByID(ctx, contactDetail.ID); err != nil {
		return nil, fault.Wrap(err)
	}

	userCtx, ok := middleware.UserFromContext(ctx)
	if !ok {
		err := errors.New("user not authenticated")
		return nil, fault.Wrap(err)
	}

	if userCtx.Role == string(user.RoleAdmin) && contactDetail.SalesPerson != nil {
		salesperson, err := m.userAccessor.GetUser(ctx, nil, &contactDetail.SalesPerson.Email)
		if err != nil {
			return nil, fault.Wrap(err)
		}
		contactDetail.SalesPersonID = &salesperson.ID
	}
	contactDetail.SalesPerson = nil

	updatedClient, err := m.accessor.Update(ctx, &contactDetail)
	if err != nil {
		return nil, fault.Wrap(err)
	}

	return updatedClient, nil
}
