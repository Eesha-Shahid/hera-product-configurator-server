package contact

import "time"

// Pipeline stages a lead moves through. A lead's stage is derived from the
// fields the sales team already fills in, so it never drifts out of sync:
//
//	won         purchased = true
//	visited     visited_showroom = true
//	appointment a showroom appointment date is set
//	contacted   at least one follow-up date is set
//	new         none of the above
const (
	StageNew         = "new"
	StageContacted   = "contacted"
	StageAppointment = "appointment"
	StageVisited     = "visited"
	StageWon         = "won"
)

// Stages lists every stage in pipeline order.
var Stages = []string{StageNew, StageContacted, StageAppointment, StageVisited, StageWon}

// IsValidStage reports whether s is a known pipeline stage.
func IsValidStage(s string) bool {
	for _, stage := range Stages {
		if stage == s {
			return true
		}
	}
	return false
}

const (
	// A brand-new lead should get its first follow-up within this window.
	FirstFollowUpWindow = 2 * 24 * time.Hour
	// After a follow-up, the next one is due after this window.
	NextFollowUpWindow = 7 * 24 * time.Hour
	// Appointments within this window count as "upcoming".
	UpcomingAppointmentWindow = 7 * 24 * time.Hour
	// Leads created within this window count as "new this week".
	NewLeadWindow = 7 * 24 * time.Hour
)

// stageSQL is the SQL twin of StageOf. Keep the two in sync.
const stageSQL = `CASE
	WHEN COALESCE(contacts.purchased, false) THEN 'won'
	WHEN COALESCE(contacts.visited_showroom, false) THEN 'visited'
	WHEN COALESCE(contacts.next_showroom_appointment_date, 0) > 0 THEN 'appointment'
	WHEN COALESCE(contacts.followed_up_date1, 0) > 0 THEN 'contacted'
	ELSE 'new'
END`

// followUpDueSQL is the SQL twin of IsFollowUpDue. It takes two parameters:
// the cut-off for a first follow-up and the cut-off for the next one.
const followUpDueSQL = `(COALESCE(contacts.purchased, false) = false
	AND COALESCE(contacts.followed_up_date3, 0) = 0
	AND (
		(COALESCE(contacts.followed_up_date1, 0) = 0 AND contacts.created_at <= ?)
		OR (COALESCE(contacts.followed_up_date1, 0) > 0
			AND GREATEST(COALESCE(contacts.followed_up_date1, 0), COALESCE(contacts.followed_up_date2, 0)) <= ?)
	))`

func isSet(v *int64) bool { return v != nil && *v > 0 }

func isTrue(v *bool) bool { return v != nil && *v }

// StageOf returns the pipeline stage of a contact.
func StageOf(c *Contact) string {
	switch {
	case isTrue(c.Purchased):
		return StageWon
	case isTrue(c.VisitedShowroom):
		return StageVisited
	case isSet(c.NextShowroomAppointmentDate):
		return StageAppointment
	case isSet(c.FollowedUpDate1):
		return StageContacted
	default:
		return StageNew
	}
}

// IsFollowUpDue reports whether a contact needs a follow-up at time now:
// it hasn't purchased, hasn't used all three follow-ups, and either has never
// been followed up and is older than FirstFollowUpWindow, or was last
// followed up more than NextFollowUpWindow ago.
func IsFollowUpDue(c *Contact, now time.Time) bool {
	if isTrue(c.Purchased) || isSet(c.FollowedUpDate3) {
		return false
	}
	if !isSet(c.FollowedUpDate1) {
		return int64(c.CreatedAt) <= now.Add(-FirstFollowUpWindow).Unix()
	}
	last := *c.FollowedUpDate1
	if isSet(c.FollowedUpDate2) && *c.FollowedUpDate2 > last {
		last = *c.FollowedUpDate2
	}
	return last <= now.Add(-NextFollowUpWindow).Unix()
}

// Decorate fills in the derived fields of a contact.
func Decorate(c *Contact, now time.Time) {
	c.Stage = StageOf(c)
	c.FollowUpDue = IsFollowUpDue(c, now)
}
