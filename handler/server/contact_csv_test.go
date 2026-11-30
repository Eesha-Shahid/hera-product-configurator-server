package server

import (
	"bytes"
	"encoding/csv"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	contactPkg "github.com/shopxr-lib/hera-product-configurator-server/internal/pkg/contact"
)

func TestWriteContactsCSV(t *testing.T) {
	phase := 1
	date := int64(1764547200) // 2025-12-01
	yes := true
	notes := "=HYPERLINK(\"http://evil\")"

	contacts := []*contactPkg.Contact{{
		ID:                  7,
		Name:                "Mei Ling",
		Email:               "mei@example.com",
		Phone:               "+6591234567",
		CustomerBuyingPhase: &phase,
		FollowedUpDate1:     &date,
		Purchased:           &yes,
		Notes:               &notes,
		Stage:               contactPkg.StageWon,
		CreatedAt:           int(date),
		UpdatedAt:           int(date),
	}}

	var buf bytes.Buffer
	require.NoError(t, writeContactsCSV(&buf, contacts))

	rows, err := csv.NewReader(&buf).ReadAll()
	require.NoError(t, err)
	require.Len(t, rows, 2)
	assert.Equal(t, contactCSVHeader, rows[0])

	row := rows[1]
	assert.Equal(t, "7", row[0])
	assert.Equal(t, "Mei Ling", row[1])
	assert.Equal(t, "'+6591234567", row[3], "phone numbers starting with + are escaped")
	assert.Equal(t, "won", row[4])
	assert.Equal(t, "Collected keys", row[6])
	assert.Equal(t, "2025-12-01", row[9])
	assert.Equal(t, "Yes", row[14])
	assert.Equal(t, "'=HYPERLINK(\"http://evil\")", row[19], "formulas are neutralised")
}
