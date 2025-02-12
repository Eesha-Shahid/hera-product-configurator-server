package server

import (
	"net/http"

	"github.com/Southclaws/fault/fctx"
	"github.com/go-chi/render"
	"github.com/shopxr-lib/hera-product-configurator-server/api"
	"github.com/shopxr-lib/hera-product-configurator-server/internal/modules/product_set"
)

type ProductSetHandler struct {
	module product_set.Module
}

func (h *ProductSetHandler) Get(w http.ResponseWriter, r *http.Request) {
	req := &api.GetProductSetRequest{}

	if err := render.Bind(r, req); err != nil {
		ec := fctx.Unwrap(err)
		render.Render(w, r, api.ErrInvalidRequest(err, api.WithMeta(ec)))
		return
	}

	productsSet, err := h.module.GetProductSet(r.Context(), req.ClientID)
	if err != nil {
		render.Render(w, r, api.ErrServerError(err, api.WithErrMsg("Failed to get product set")))
		return
	}

	render.Render(w, r, &api.GetProductSetResponse{
		ProductSets: toApiProductSets(productsSet),
	})

}

func toApiProductSets(productSets []*product_set.ProductSet) []*api.ProductSet {
	apiProductSets := make([]*api.ProductSet, len(productSets))
	for i, ps := range productSets {
		apiProductSets[i] = &api.ProductSet{
			ID:            ps.ID,
			Name:          ps.Name,
			Logo:          ps.Logo,
			ProductSetKey: ps.ProductSetKey,
		}
	}
	return apiProductSets
}

func NewProductSetHandler(module product_set.Module) *ProductSetHandler {
	return &ProductSetHandler{
		module: module,
	}
}
