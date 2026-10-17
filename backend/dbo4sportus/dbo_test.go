package dbo4sportus

import (
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
)

func TestItemAndSpotValidation(t *testing.T) {
	created := time.Date(2024, 1, 1, 0, 0, 0, 0, time.UTC)
	updated := created.Add(time.Hour)
	for name, item := range map[string]Item{
		"valid":                  {UserID: "u1", Status: "active", DtCreated: created, DtUpdated: updated},
		"valid_deleted":          {UserID: "u1", Status: "deleted", DtCreated: created, DtUpdated: updated},
		"missing_user":           {Status: "active", DtCreated: created, DtUpdated: updated},
		"whitespace_user":        {UserID: "  ", Status: "active", DtCreated: created, DtUpdated: updated},
		"missing_dt_created":     {UserID: "u1", Status: "active", DtUpdated: updated},
		"missing_dt_updated":     {UserID: "u1", Status: "active", DtCreated: created},
		"updated_before_created": {UserID: "u1", Status: "active", DtCreated: updated, DtUpdated: created},
		"status_with_spaces":     {UserID: "u1", Status: " active", DtCreated: created, DtUpdated: updated},
		"missing_status":         {UserID: "u1", DtCreated: created, DtUpdated: updated},
		"unknown_status":         {UserID: "u1", Status: "archived", DtCreated: created, DtUpdated: updated},
	} {
		t.Run("item/"+name, func(t *testing.T) {
			if name == "valid" || name == "valid_deleted" {
				assert.NoError(t, item.Validate())
			} else {
				assert.Error(t, item.Validate())
			}
		})
	}
	assert.NoError(t, Spot{SpotBrief: SpotBrief{Title: "Spot"}}.Validate())
	assert.Error(t, Spot{SpotBrief: SpotBrief{Title: " "}}.Validate())
	assert.NoError(t, SpotVisit{UserID: "u1", SpotID: "s1", CheckedInAt: created}.Validate())
	assert.NoError(t, SpotVisit{UserID: "u1", SpotID: "s1", CheckedInAt: created, CheckedOutAt: created.Add(time.Hour)}.Validate())
	assert.Error(t, SpotVisit{UserID: "", SpotID: "s1", CheckedInAt: created}.Validate())
	assert.Error(t, SpotVisit{UserID: "u1", SpotID: "", CheckedInAt: created}.Validate())
	assert.Error(t, SpotVisit{UserID: "u1", SpotID: "s1", CheckedInAt: created, CheckedOutAt: created.Add(-time.Second)}.Validate())
}

func TestModelValidate(t *testing.T) { assert.NoError(t, Model{Brand: "Duotone"}.Validate()) }
