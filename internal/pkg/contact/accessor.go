package contact

import (
	"context"

	"github.com/Southclaws/fault"
	"github.com/shopxr-lib/hera-product-configurator-server/lib/util"
	"gorm.io/gorm"
)

type Accessor interface {
	GetByKeys(ctx context.Context, email string, phone string) (*Contact, error)
	GetByID(ctx context.Context, id int) (*Contact, error)
	Get(ctx context.Context, salespersonEmail *string, pagination util.Pagination, filters ContactFilters) ([]*Contact, int, error)
	Create(ctx context.Context, contact CreateContact) (int, error)
	Update(ctx context.Context, contact *Contact) (*Contact, error)
}

type accessor struct {
	db *gorm.DB
}

func (a *accessor) GetByKeys(ctx context.Context, email string, phone string) (*Contact, error) {
	contact := &Contact{}
	err := a.db.WithContext(ctx).Where(&Contact{
		Email: email,
		Phone: phone,
	}).First(contact).Error
	if err != nil {
		return nil, fault.Wrap(err)
	}

	return contact, nil
}

func (a *accessor) GetByID(ctx context.Context, id int) (*Contact, error) {
	contact := &Contact{}
	err := a.db.WithContext(ctx).First(contact, id).Error
	if err != nil {
		return nil, fault.Wrap(err)
	}
	return contact, nil
}

func (a *accessor) Get(ctx context.Context, salespersonEmail *string, pagination util.Pagination, filters ContactFilters) ([]*Contact, int, error) {
	var (
		contacts   []*Contact
		totalCount int64
		offset     = (pagination.Page - 1) * pagination.ItemsPerPage
		queryDB    = a.db.WithContext(ctx).Model(&Contact{}).
				Preload("ConfigurationSessions", func(db *gorm.DB) *gorm.DB {
				return db.Order("created_at DESC")
			}).
			Preload("SalesPerson", func(db *gorm.DB) *gorm.DB {
				return db.WithContext(ctx).Select("id, name, email")
			})
	)

	if salespersonEmail != nil {
		queryDB = queryDB.
			Joins("JOIN users ON contacts.sales_person_id = users.id").
			Where("users.email = ?", salespersonEmail)
	}

	if filters.Search != nil {
		search := "%" + *filters.Search + "%"

		if salespersonEmail != nil {
			queryDB = queryDB.Where("contacts.email ILIKE ?", search)
		} else {
			queryDB = queryDB.
				Joins("LEFT JOIN users ON users.id = contacts.sales_person_id").
				Where("contacts.email ILIKE ? OR users.email ILIKE ?", search, search)
		}
	}

	if filters.BuyingPhase != nil {
		queryDB = queryDB.Where(&Contact{CustomerBuyingPhase: filters.BuyingPhase})
	}

	if filters.VisitedShowroom != nil {
		queryDB = queryDB.Where(&Contact{VisitedShowroom: filters.VisitedShowroom})
	}

	if filters.Purchased != nil {
		queryDB = queryDB.Where(&Contact{Purchased: filters.Purchased})
	}

	if err := queryDB.Count(&totalCount).Error; err != nil {
		return nil, 0, fault.Wrap(err)
	}

	err := queryDB.Offset(offset).Limit(pagination.ItemsPerPage).Find(&contacts).Error
	if err != nil {
		return nil, 0, fault.Wrap(err)
	}

	totalPages := int((totalCount + int64(pagination.ItemsPerPage) - 1) / int64(pagination.ItemsPerPage))
	return contacts, totalPages, nil
}

func (a *accessor) Create(ctx context.Context, contact CreateContact) (int, error) {
	c := &Contact{
		Name:  contact.Name,
		Email: contact.Email,
		Phone: contact.Phone,
	}
	if err := a.db.WithContext(ctx).Create(&c).Error; err != nil {
		return 0, fault.Wrap(err)
	}

	return c.ID, nil
}

func (a *accessor) Update(ctx context.Context, contact *Contact) (*Contact, error) {
	if err := a.db.WithContext(ctx).
		Where("id = ?", contact.ID).
		Updates(contact).Error; err != nil {
		return nil, fault.Wrap(err)
	}

	updatedContact := &Contact{}
	if err := a.db.WithContext(ctx).
		Where("id = ?", contact.ID).
		Preload("SalesPerson", func(db *gorm.DB) *gorm.DB {
			return db.WithContext(ctx).
				Select("id, name, email")
		}).
		First(updatedContact).Error; err != nil {
		return nil, fault.Wrap(err)
	}

	return updatedContact, nil
}

func NewAccessor(db *gorm.DB) Accessor {
	return &accessor{
		db: db,
	}
}
