package contact

import (
	"context"
	"time"

	"github.com/Southclaws/fault"
	"github.com/google/uuid"
	"github.com/shopxr-lib/hera-product-configurator-server/lib/util"
	"gorm.io/gorm"
)

type Accessor interface {
	GetByKeys(ctx context.Context, email string, phone string) (*Contact, error)
	GetByID(ctx context.Context, id int) (*Contact, error)
	Get(ctx context.Context, salespersonEmail *string, pagination util.Pagination, filters ContactFilters) ([]*Contact, int, error)
	Export(ctx context.Context, salespersonEmail *string, filters ContactFilters, limit int) ([]*Contact, error)
	Stats(ctx context.Context, salespersonEmail *string, filters ContactFilters) (*Stats, error)
	BulkAssign(ctx context.Context, ids []int, salesPersonID *uuid.UUID) (int64, error)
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

// scoped builds the filtered base query shared by Get, Export and Stats.
func (a *accessor) scoped(ctx context.Context, salespersonEmail *string, filters ContactFilters, now time.Time) *gorm.DB {
	queryDB := a.db.WithContext(ctx).Model(&Contact{})

	if salespersonEmail != nil {
		queryDB = queryDB.
			Joins("JOIN users ON contacts.sales_person_id = users.id").
			Where("users.email = ?", salespersonEmail)
	}

	if filters.Search != nil {
		search := "%" + *filters.Search + "%"

		if salespersonEmail != nil {
			queryDB = queryDB.Where("contacts.email ILIKE ? OR contacts.name ILIKE ? OR contacts.phone ILIKE ?", search, search, search)
		} else {
			queryDB = queryDB.
				Joins("LEFT JOIN users ON users.id = contacts.sales_person_id").
				Where("contacts.email ILIKE ? OR contacts.name ILIKE ? OR contacts.phone ILIKE ? OR users.email ILIKE ?", search, search, search, search)
		}
	}

	if filters.BuyingPhase != nil {
		queryDB = queryDB.Where("contacts.customer_buying_phase = ?", *filters.BuyingPhase)
	}

	if filters.VisitedShowroom != nil {
		queryDB = queryDB.Where("COALESCE(contacts.visited_showroom, false) = ?", *filters.VisitedShowroom)
	}

	if filters.Purchased != nil {
		queryDB = queryDB.Where("COALESCE(contacts.purchased, false) = ?", *filters.Purchased)
	}

	if filters.Stage != nil && IsValidStage(*filters.Stage) {
		queryDB = queryDB.Where("("+stageSQL+") = ?", *filters.Stage)
	}

	if filters.Assignment != nil {
		switch *filters.Assignment {
		case AssignmentAssigned:
			queryDB = queryDB.Where("contacts.sales_person_id IS NOT NULL")
		case AssignmentUnassigned:
			queryDB = queryDB.Where("contacts.sales_person_id IS NULL")
		}
	}

	if filters.SalesPersonEmail != nil && salespersonEmail == nil {
		queryDB = queryDB.Where("contacts.sales_person_id IN (SELECT id FROM users WHERE email = ?)", *filters.SalesPersonEmail)
	}

	if filters.FollowUpDue != nil && *filters.FollowUpDue {
		queryDB = queryDB.Where(followUpDueSQL,
			now.Add(-FirstFollowUpWindow).Unix(),
			now.Add(-NextFollowUpWindow).Unix(),
		)
	}

	return queryDB
}

func withRelations(ctx context.Context, queryDB *gorm.DB) *gorm.DB {
	return queryDB.
		Preload("ConfigurationSessions", func(db *gorm.DB) *gorm.DB {
			return db.Order("created_at DESC")
		}).
		Preload("SalesPerson", func(db *gorm.DB) *gorm.DB {
			return db.WithContext(ctx).Select("id, name, email")
		})
}

func (a *accessor) Get(ctx context.Context, salespersonEmail *string, pagination util.Pagination, filters ContactFilters) ([]*Contact, int, error) {
	var (
		contacts   []*Contact
		totalCount int64
		now        = time.Now()
		offset     = (pagination.Page - 1) * pagination.ItemsPerPage
	)

	if err := a.scoped(ctx, salespersonEmail, filters, now).Count(&totalCount).Error; err != nil {
		return nil, 0, fault.Wrap(err)
	}

	err := withRelations(ctx, a.scoped(ctx, salespersonEmail, filters, now)).
		Order(OrderClause(filters.Sort)).
		Offset(offset).
		Limit(pagination.ItemsPerPage).
		Find(&contacts).Error
	if err != nil {
		return nil, 0, fault.Wrap(err)
	}

	for _, c := range contacts {
		Decorate(c, now)
	}

	totalPages := int((totalCount + int64(pagination.ItemsPerPage) - 1) / int64(pagination.ItemsPerPage))
	return contacts, totalPages, nil
}

// Export returns up to limit contacts matching the filters, for CSV export.
func (a *accessor) Export(ctx context.Context, salespersonEmail *string, filters ContactFilters, limit int) ([]*Contact, error) {
	var (
		contacts []*Contact
		now      = time.Now()
	)

	err := withRelations(ctx, a.scoped(ctx, salespersonEmail, filters, now)).
		Order(OrderClause(filters.Sort)).
		Limit(limit).
		Find(&contacts).Error
	if err != nil {
		return nil, fault.Wrap(err)
	}

	for _, c := range contacts {
		Decorate(c, now)
	}
	return contacts, nil
}

type statsRow struct {
	Total                int64
	StageNew             int64
	StageContacted       int64
	StageAppointment     int64
	StageVisited         int64
	StageWon             int64
	NewThisWeek          int64
	FollowUpsDue         int64
	UpcomingAppointments int64
	Unassigned           int64
}

// Stats summarises the pipeline for the contacts matching the filters.
// The stage filter is ignored so every stage still gets a count.
func (a *accessor) Stats(ctx context.Context, salespersonEmail *string, filters ContactFilters) (*Stats, error) {
	now := time.Now()
	filters.Stage = nil

	stageCount := func(stage string) string {
		return "COALESCE(SUM(CASE WHEN (" + stageSQL + ") = '" + stage + "' THEN 1 ELSE 0 END), 0)"
	}

	selectSQL := "COUNT(*) AS total, " +
		stageCount(StageNew) + " AS stage_new, " +
		stageCount(StageContacted) + " AS stage_contacted, " +
		stageCount(StageAppointment) + " AS stage_appointment, " +
		stageCount(StageVisited) + " AS stage_visited, " +
		stageCount(StageWon) + " AS stage_won, " +
		"COALESCE(SUM(CASE WHEN contacts.created_at >= ? THEN 1 ELSE 0 END), 0) AS new_this_week, " +
		"COALESCE(SUM(CASE WHEN " + followUpDueSQL + " THEN 1 ELSE 0 END), 0) AS follow_ups_due, " +
		"COALESCE(SUM(CASE WHEN COALESCE(contacts.visited_showroom, false) = false AND contacts.next_showroom_appointment_date BETWEEN ? AND ? THEN 1 ELSE 0 END), 0) AS upcoming_appointments, " +
		"COALESCE(SUM(CASE WHEN contacts.sales_person_id IS NULL THEN 1 ELSE 0 END), 0) AS unassigned"

	row := statsRow{}
	err := a.scoped(ctx, salespersonEmail, filters, now).
		Select(selectSQL,
			now.Add(-NewLeadWindow).Unix(),
			now.Add(-FirstFollowUpWindow).Unix(),
			now.Add(-NextFollowUpWindow).Unix(),
			now.Unix(),
			now.Add(UpcomingAppointmentWindow).Unix(),
		).
		Scan(&row).Error
	if err != nil {
		return nil, fault.Wrap(err)
	}

	stats := &Stats{
		Total: row.Total,
		ByStage: map[string]int64{
			StageNew:         row.StageNew,
			StageContacted:   row.StageContacted,
			StageAppointment: row.StageAppointment,
			StageVisited:     row.StageVisited,
			StageWon:         row.StageWon,
		},
		NewThisWeek:          row.NewThisWeek,
		FollowUpsDue:         row.FollowUpsDue,
		UpcomingAppointments: row.UpcomingAppointments,
		Unassigned:           row.Unassigned,
	}
	if row.Total > 0 {
		stats.ConversionRate = float64(row.StageWon) / float64(row.Total)
	}
	return stats, nil
}

// BulkAssign sets (or clears, when salesPersonID is nil) the salesperson of
// the given contacts and returns how many rows changed.
func (a *accessor) BulkAssign(ctx context.Context, ids []int, salesPersonID *uuid.UUID) (int64, error) {
	var value interface{} = gorm.Expr("NULL")
	if salesPersonID != nil {
		value = *salesPersonID
	}

	result := a.db.WithContext(ctx).
		Model(&Contact{}).
		Where("id IN ?", ids).
		Updates(map[string]interface{}{
			"sales_person_id": value,
			"updated_at":      time.Now().Unix(),
		})
	if result.Error != nil {
		return 0, fault.Wrap(result.Error)
	}
	return result.RowsAffected, nil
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

	Decorate(updatedContact, time.Now())
	return updatedContact, nil
}

func NewAccessor(db *gorm.DB) Accessor {
	return &accessor{
		db: db,
	}
}
