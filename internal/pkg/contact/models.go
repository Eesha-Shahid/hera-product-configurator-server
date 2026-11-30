package contact

import (
	"github.com/google/uuid"
	"github.com/shopxr-lib/hera-product-configurator-server/internal/pkg/configuration_session"
	"github.com/shopxr-lib/hera-product-configurator-server/internal/pkg/user"
)

type Contact struct {
	ID                          int        `json:"id"`
	Name                        string     `json:"name"`
	Email                       string     `json:"email"`
	Phone                       string     `json:"phone"`
	CustomerBuyingPhase         *int       `json:"customer_buying_phase"`
	KeyCollectionDate           *int64     `json:"key_collection_date"`
	InterestedProducts          *string    `json:"interested_products"`
	FollowedUpDate1             *int64     `json:"followed_up_date_1"`
	FollowedUpDate2             *int64     `json:"followed_up_date_2"`
	FollowedUpDate3             *int64     `json:"followed_up_date_3"`
	VisitedShowroom             *bool      `json:"visited_showroom"`
	NextShowroomAppointmentDate *int64     `json:"next_showroom_appointment_date"`
	Purchased                   *bool      `json:"purchased"`
	SalesPersonID               *uuid.UUID `json:"-"`
	Notes                       *string    `json:"notes"`
	CreatedAt                   int        `json:"created_at" gorm:"autoCreateTime"`
	UpdatedAt                   int        `json:"updated_at" gorm:"autoUpdateTime"`

	// Derived, never stored
	Stage       string `json:"stage" gorm:"-"`
	FollowUpDue bool   `json:"follow_up_due" gorm:"-"`

	// Relationships
	ConfigurationSessions []*configuration_session.ConfigurationSession `json:"configuration_sessions"`
	SalesPerson           *user.User                                    `json:"sales_person" gorm:"foreignKey:SalesPersonID;references:ID"`
}

type CreateContact struct {
	Name  string
	Email string
	Phone string
}

type ContactFilters struct {
	Search          *string
	BuyingPhase     *int
	VisitedShowroom *bool
	Purchased       *bool

	// Stage limits results to one pipeline stage (see pipeline.go).
	Stage *string
	// Assignment is "assigned" or "unassigned".
	Assignment *string
	// SalesPersonEmail limits results to one salesperson's leads (admins only).
	SalesPersonEmail *string
	// FollowUpDue limits results to leads that need a follow-up now.
	FollowUpDue *bool
	// Sort is one of the Sort* constants; unknown values fall back to newest first.
	Sort string
}

const (
	AssignmentAssigned   = "assigned"
	AssignmentUnassigned = "unassigned"
)

const (
	SortNewest      = "newest"
	SortOldest      = "oldest"
	SortName        = "name"
	SortUpdated     = "updated"
	SortAppointment = "appointment"
)

var orderClauses = map[string]string{
	SortNewest:      "contacts.created_at DESC",
	SortOldest:      "contacts.created_at ASC",
	SortName:        "contacts.name ASC",
	SortUpdated:     "contacts.updated_at DESC",
	SortAppointment: "COALESCE(NULLIF(contacts.next_showroom_appointment_date, 0), 9223372036854775807) ASC",
}

// OrderClause maps a sort key to a safe ORDER BY clause.
func OrderClause(sort string) string {
	if clause, ok := orderClauses[sort]; ok {
		return clause
	}
	return orderClauses[SortNewest]
}

// Stats summarises the pipeline for the lead tracker dashboard.
type Stats struct {
	Total                int64            `json:"total"`
	ByStage              map[string]int64 `json:"by_stage"`
	NewThisWeek          int64            `json:"new_this_week"`
	FollowUpsDue         int64            `json:"follow_ups_due"`
	UpcomingAppointments int64            `json:"upcoming_appointments"`
	Unassigned           int64            `json:"unassigned"`
	ConversionRate       float64          `json:"conversion_rate"`
}
