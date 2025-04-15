package product_set

import (
	"context"

	"github.com/Southclaws/fault"
	"gorm.io/gorm"
)

type Accessor interface {
	GetProductSet(ctx context.Context, clientID int) ([]*ProductSet, error)
}

type accessor struct {
	db *gorm.DB
}

func (a *accessor) GetProductSet(ctx context.Context, clientID int) ([]*ProductSet, error) {
	var productSets []*ProductSet
	if err := a.db.WithContext(ctx).Where(&ProductSet{
		ClientID: clientID,
	}).Find(&productSets).Error; err != nil {
		return nil, fault.Wrap(err)
	}

	return productSets, nil
}

func NewAccessor(db *gorm.DB) *accessor {
	return &accessor{db: db}
}
