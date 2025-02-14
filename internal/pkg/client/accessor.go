package client

import (
	"context"

	"github.com/Southclaws/fault"
	"gorm.io/gorm"
)

type Accessor interface {
	GetClient(ctx context.Context, id int) (*Client, error)
}

type accessor struct {
	db *gorm.DB
}

func (a *accessor) GetClient(ctx context.Context, id int) (*Client, error) {
	client := &Client{}
	err := a.db.WithContext(ctx).First(client, id).Error
	if err != nil {
		return nil, fault.Wrap(err)
	}
	return client, nil
}

func NewAccessor(db *gorm.DB) *accessor {
	return &accessor{
		db: db,
	}
}
