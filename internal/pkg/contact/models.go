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
	CreatedAt                   int        `gorm:"autoCreateTime"`
	UpdatedAt                   int        `gorm:"autoUpdateTime"`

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
}
