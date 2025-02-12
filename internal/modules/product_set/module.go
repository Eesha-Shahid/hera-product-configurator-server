package product_set

import (
	"context"

	"github.com/Southclaws/fault"
	"github.com/shopxr-lib/hera-product-configurator-server/internal/pkg/product_set"
)

type Module interface {
	GetProductSet(ctx context.Context, clientID int) ([]*ProductSet, error)
}

type module struct {
	accessor product_set.Accessor
}

func (m *module) GetProductSet(ctx context.Context, clientID int) ([]*ProductSet, error) {
	productSets, err := m.accessor.GetProductSet(ctx, clientID)
	if err != nil {
		return nil, fault.Wrap(err)
	}

	ret := make([]*ProductSet, len(productSets))
	for i, ps := range productSets {
		ret[i] = &ProductSet{
			ID:            ps.ID,
			Name:          ps.Name,
			Logo:          ps.Logo,
			ProductSetKey: ps.ProductSetKey,
		}
	}

	return ret, nil
}

func NewModule(accessor product_set.Accessor) *module {
	return &module{
		accessor: accessor,
	}
}
