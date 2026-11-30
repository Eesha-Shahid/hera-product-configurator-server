package contact

import (
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
)

func i64(v int64) *int64 { return &v }
func boolp(v bool) *bool { return &v }

func TestStageOf(t *testing.T) {
	now := time.Now().Unix()
	cases := []struct {
		name string
		c    Contact
		want string
	}{
		{"empty lead is new", Contact{}, StageNew},
		{"zero dates still new", Contact{FollowedUpDate1: i64(0), NextShowroomAppointmentDate: i64(0)}, StageNew},
		{"followed up", Contact{FollowedUpDate1: i64(now)}, StageContacted},
		{"appointment booked", Contact{FollowedUpDate1: i64(now), NextShowroomAppointmentDate: i64(now)}, StageAppointment},
		{"visited showroom", Contact{NextShowroomAppointmentDate: i64(now), VisitedShowroom: boolp(true)}, StageVisited},
		{"not visited stays at appointment", Contact{NextShowroomAppointmentDate: i64(now), VisitedShowroom: boolp(false)}, StageAppointment},
		{"purchased wins over everything", Contact{VisitedShowroom: boolp(true), Purchased: boolp(true)}, StageWon},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			assert.Equal(t, tc.want, StageOf(&tc.c))
		})
	}
}

func TestIsFollowUpDue(t *testing.T) {
	now := time.Date(2026, 12, 1, 12, 0, 0, 0, time.UTC)
	daysAgo := func(d int) int64 { return now.Add(-time.Duration(d) * 24 * time.Hour).Unix() }

	cases := []struct {
		name string
		c    Contact
		want bool
	}{
		{"fresh lead not due yet", Contact{CreatedAt: int(daysAgo(1))}, false},
		{"lead older than 2 days with no follow-up is due", Contact{CreatedAt: int(daysAgo(3))}, true},
		{"recent follow-up not due", Contact{CreatedAt: int(daysAgo(10)), FollowedUpDate1: i64(daysAgo(2))}, false},
		{"follow-up a week ago is due", Contact{CreatedAt: int(daysAgo(20)), FollowedUpDate1: i64(daysAgo(8))}, true},
		{"second follow-up resets the clock", Contact{CreatedAt: int(daysAgo(20)), FollowedUpDate1: i64(daysAgo(15)), FollowedUpDate2: i64(daysAgo(1))}, false},
		{"all three follow-ups used", Contact{CreatedAt: int(daysAgo(30)), FollowedUpDate1: i64(daysAgo(25)), FollowedUpDate2: i64(daysAgo(20)), FollowedUpDate3: i64(daysAgo(15))}, false},
		{"purchased leads never due", Contact{CreatedAt: int(daysAgo(30)), Purchased: boolp(true)}, false},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			assert.Equal(t, tc.want, IsFollowUpDue(&tc.c, now))
		})
	}
}

func TestIsValidStage(t *testing.T) {
	for _, s := range Stages {
		assert.True(t, IsValidStage(s))
	}
	assert.False(t, IsValidStage("lost"))
	assert.False(t, IsValidStage(""))
}

func TestParseSort(t *testing.T) {
	assert.Equal(t, "contacts.created_at DESC", OrderClause(""))
	assert.Equal(t, "contacts.created_at DESC", OrderClause("unknown; DROP TABLE contacts"))
	assert.Equal(t, "contacts.created_at ASC", OrderClause(SortOldest))
	assert.Equal(t, "contacts.name ASC", OrderClause(SortName))
}
