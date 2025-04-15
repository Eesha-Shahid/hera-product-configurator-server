package server

import (
	"fmt"
	"net/http"
	"strconv"

	"github.com/Southclaws/fault/fctx"
	"github.com/go-chi/chi/v5"
	"github.com/go-chi/render"
	"github.com/shopxr-lib/hera-product-configurator-server/api"
	"github.com/shopxr-lib/hera-product-configurator-server/internal/modules/contact"
	contactPkg "github.com/shopxr-lib/hera-product-configurator-server/internal/pkg/contact"
	"github.com/shopxr-lib/hera-product-configurator-server/lib/httputil"
	"github.com/shopxr-lib/hera-product-configurator-server/lib/util"
)

type ContactHandler struct {
	module contact.Module
}

func NewContactHandler(module contact.Module) *ContactHandler {
	return &ContactHandler{
		module: module,
	}
}

func (h *ContactHandler) GetContacts(w http.ResponseWriter, r *http.Request) {
	var (
		pagination = util.ParsePagination(r, false)
		filters    = ParseContactFilters(r)
	)
	contacts, totalPages, err := h.module.GetContacts(r.Context(), *pagination, filters)

	if err != nil {
		ec := fctx.Unwrap(err)
		httputil.LoggerFromContext(r.Context()).Error(fmt.Sprintf("%+v: %+v", err, ec))
		render.Render(w, r, api.ErrServerError(err, api.WithErrMsg(err.Error())))
		return
	}

	render.Render(w, r, &api.AllContactsResponse{
		Response: api.Response{
			Message: "Contacts retrieved successfully",
		},
		TotalPages: totalPages,
		Contacts:   contacts,
	})
}

func (h *ContactHandler) UpdateContact(w http.ResponseWriter, r *http.Request) {
	req := &api.UpdateContactRequest{}

	if err := render.Bind(r, req); err != nil {
		ec := fctx.Unwrap(err)
		render.Render(w, r, api.ErrInvalidRequest(err, api.WithMeta(ec)))
		return
	}

	contactID := chi.URLParam(r, "id")
	id, err := strconv.Atoi(contactID)
	if err != nil {
		render.Render(w, r, api.ErrInvalidRequest(err))
		return
	}

	if id != req.ID {
		meta := fmt.Sprintf("contact ID mismatch: expected %d, got %s", req.ID, contactID)
		render.Render(w, r, api.ErrInvalidRequest(err, api.WithMeta(meta)))
		return
	}

	newContact := toContactModel(req)

	updatedContact, err := h.module.UpdateContact(r.Context(), *newContact)
	if err != nil {
		ec := fctx.Unwrap(err)
		render.Render(w, r, api.ErrServerError(err, api.WithMeta(ec)))
		return
	}

	render.Render(w, r, &api.UpdateContactResponse{
		Response: api.Response{
			Message: "Contact updated successfully",
		},
		Contact: *updatedContact,
	})
}

func ParseContactFilters(r *http.Request) contactPkg.ContactFilters {
	query := r.URL.Query()
	return contactPkg.ContactFilters{
		Search:          util.ParseString(query.Get("search")),
		BuyingPhase:     util.ParseInt(query.Get("buying_phase")),
		VisitedShowroom: util.ParseBool(query.Get("visited_showroom")),
		Purchased:       util.ParseBool(query.Get("purchased")),
	}
}

func toContactModel(req *api.UpdateContactRequest) *contactPkg.Contact {
	return &contactPkg.Contact{
		ID:                          req.ID,
		CustomerBuyingPhase:         req.CustomerBuyingPhase,
		KeyCollectionDate:           req.KeyCollectionDate,
		InterestedProducts:          req.InterestedProducts,
		FollowedUpDate1:             req.FollowedUpDate1,
		FollowedUpDate2:             req.FollowedUpDate2,
		FollowedUpDate3:             req.FollowedUpDate3,
		VisitedShowroom:             req.VisitedShowroom,
		NextShowroomAppointmentDate: req.NextShowroomAppointmentDate,
		Purchased:                   req.Purchased,
		Notes:                       req.Notes,
		SalesPerson:                 req.SalesPerson,
	}
}
