package contact

import (
	"context"

	"github.com/Southclaws/fault"
	"gorm.io/gorm"
)

type Accessor interface {
	GetContact(ctx context.Context, email string, phone string) (*Contact, error)
	CreateContact(ctx context.Context, contact CreateContact) (int, error)
}

type accessor struct {
	db *gorm.DB
}

func (a *accessor) GetContact(ctx context.Context, email string, phone string) (*Contact, error) {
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

func (a *accessor) CreateContact(ctx context.Context, contact CreateContact) (int, error) {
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

func NewAccessor(db *gorm.DB) Accessor {
	return &accessor{
		db: db,
	}
}
