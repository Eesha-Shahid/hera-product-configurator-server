package contact

import (
	"context"
	"errors"

	"github.com/Southclaws/fault"
	"github.com/google/uuid"
	"github.com/shopxr-lib/hera-product-configurator-server/internal/middleware"
	"github.com/shopxr-lib/hera-product-configurator-server/internal/pkg/configuration_session"
	"github.com/shopxr-lib/hera-product-configurator-server/internal/pkg/contact"
	"github.com/shopxr-lib/hera-product-configurator-server/internal/pkg/user"
	"github.com/shopxr-lib/hera-product-configurator-server/lib/util"
)

type Module interface {
	GetContacts(ctx context.Context, pagination util.Pagination, filters contact.ContactFilters) ([]*contact.Contact, int, error)
	UpdateContact(ctx context.Context, contactDetail contact.Contact) (*contact.Contact, error)
	GetStats(ctx context.Context, filters contact.ContactFilters) (*contact.Stats, error)
	ExportContacts(ctx context.Context, filters contact.ContactFilters) ([]*contact.Contact, error)
	BulkAssign(ctx context.Context, ids []int, salesPersonEmail string) (int64, error)
}

// MaxExportRows caps a single CSV export.
const MaxExportRows = 5000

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

// scope returns the salesperson email that limits what the current user can
// see: salespeople only see their own leads, admins see everything.
func scope(ctx context.Context) (*string, error) {
	userCtx, ok := middleware.UserFromContext(ctx)
	if !ok {
		return nil, fault.Wrap(errors.New("user not authenticated"))
	}
	if userCtx.Role == string(user.RoleSalesperson) {
		email := userCtx.Email
		return &email, nil
	}
	return nil, nil
}

func withSessionLinks(contacts []*contact.Contact) {
	for _, c := range contacts {
		for _, session := range c.ConfigurationSessions {
			link := util.BuildSessionLink(session.SessionKey)
			session.SessionLink = &link
		}
	}
}

func (m *module) GetContacts(ctx context.Context, pagination util.Pagination, filters contact.ContactFilters) ([]*contact.Contact, int, error) {
	salespersonEmail, err := scope(ctx)
	if err != nil {
		return nil, 0, err
	}

	contacts, totalPages, err := m.accessor.Get(ctx, salespersonEmail, pagination, filters)
	if err != nil {
		return nil, 0, fault.Wrap(err)
	}

	withSessionLinks(contacts)
	return contacts, totalPages, nil
}

func (m *module) GetStats(ctx context.Context, filters contact.ContactFilters) (*contact.Stats, error) {
	salespersonEmail, err := scope(ctx)
	if err != nil {
		return nil, err
	}

	stats, err := m.accessor.Stats(ctx, salespersonEmail, filters)
	if err != nil {
		return nil, fault.Wrap(err)
	}
	return stats, nil
}

func (m *module) ExportContacts(ctx context.Context, filters contact.ContactFilters) ([]*contact.Contact, error) {
	salespersonEmail, err := scope(ctx)
	if err != nil {
		return nil, err
	}

	contacts, err := m.accessor.Export(ctx, salespersonEmail, filters, MaxExportRows)
	if err != nil {
		return nil, fault.Wrap(err)
	}

	withSessionLinks(contacts)
	return contacts, nil
}

// BulkAssign assigns contacts to a salesperson. An empty email unassigns them.
func (m *module) BulkAssign(ctx context.Context, ids []int, salesPersonEmail string) (int64, error) {
	if len(ids) == 0 {
		return 0, fault.Wrap(errors.New("no contacts selected"))
	}

	var salesPersonID *uuid.UUID
	if salesPersonEmail != "" {
		salesperson, err := m.userAccessor.GetUser(ctx, nil, &salesPersonEmail)
		if err != nil {
			return 0, fault.Wrap(err)
		}
		if salesperson.Role != user.RoleSalesperson {
			return 0, fault.Wrap(errors.New("leads can only be assigned to salespeople"))
		}
		salesPersonID = &salesperson.ID
	}

	updated, err := m.accessor.BulkAssign(ctx, ids, salesPersonID)
	if err != nil {
		return 0, fault.Wrap(err)
	}
	return updated, nil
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
