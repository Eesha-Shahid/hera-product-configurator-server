package server

import (
	"encoding/csv"
	"io"
	"strconv"
	"strings"
	"time"

	contactPkg "github.com/shopxr-lib/hera-product-configurator-server/internal/pkg/contact"
)

var buyingPhaseLabels = map[int]string{
	0: "Haven't collected keys",
	1: "Collected keys",
	2: "Renovating existing house",
}

var contactCSVHeader = []string{
	"ID", "Name", "Email", "Phone", "Stage", "Follow-up due", "Buying phase",
	"Key collection date", "Interested products", "Follow-up 1", "Follow-up 2",
	"Follow-up 3", "Next showroom appointment", "Visited showroom", "Purchased",
	"Salesperson", "Salesperson email", "Saved designs", "Latest design link",
	"Notes", "Created at", "Updated at",
}

func csvDate(v *int64) string {
	if v == nil || *v <= 0 {
		return ""
	}
	return time.Unix(*v, 0).UTC().Format("2006-01-02")
}

func csvBool(v *bool) string {
	if v == nil {
		return ""
	}
	if *v {
		return "Yes"
	}
	return "No"
}

func csvString(v *string) string {
	if v == nil {
		return ""
	}
	return *v
}

// csvSafe stops spreadsheet apps from treating a cell as a formula.
func csvSafe(s string) string {
	if s != "" && strings.ContainsAny(s[:1], "=+-@") {
		return "'" + s
	}
	return s
}

func contactCSVRow(c *contactPkg.Contact) []string {
	phase := ""
	if c.CustomerBuyingPhase != nil {
		phase = buyingPhaseLabels[*c.CustomerBuyingPhase]
	}

	salesName, salesEmail := "", ""
	if c.SalesPerson != nil {
		salesName, salesEmail = c.SalesPerson.Name, c.SalesPerson.Email
	}

	latestLink := ""
	if len(c.ConfigurationSessions) > 0 && c.ConfigurationSessions[0].SessionLink != nil {
		latestLink = *c.ConfigurationSessions[0].SessionLink
	}

	followUpDue := "No"
	if c.FollowUpDue {
		followUpDue = "Yes"
	}

	created := int64(c.CreatedAt)
	updated := int64(c.UpdatedAt)

	row := []string{
		strconv.Itoa(c.ID),
		c.Name,
		c.Email,
		c.Phone,
		c.Stage,
		followUpDue,
		phase,
		csvDate(c.KeyCollectionDate),
		csvString(c.InterestedProducts),
		csvDate(c.FollowedUpDate1),
		csvDate(c.FollowedUpDate2),
		csvDate(c.FollowedUpDate3),
		csvDate(c.NextShowroomAppointmentDate),
		csvBool(c.VisitedShowroom),
		csvBool(c.Purchased),
		salesName,
		salesEmail,
		strconv.Itoa(len(c.ConfigurationSessions)),
		latestLink,
		csvString(c.Notes),
		csvDate(&created),
		csvDate(&updated),
	}
	for i := range row {
		row[i] = csvSafe(row[i])
	}
	return row
}

func writeContactsCSV(w io.Writer, contacts []*contactPkg.Contact) error {
	cw := csv.NewWriter(w)
	if err := cw.Write(contactCSVHeader); err != nil {
		return err
	}
	for _, c := range contacts {
		if err := cw.Write(contactCSVRow(c)); err != nil {
			return err
		}
	}
	cw.Flush()
	return cw.Error()
}
