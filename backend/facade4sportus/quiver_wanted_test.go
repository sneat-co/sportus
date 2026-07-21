package facade4sportus

import (
	"testing"
	"time"

	"github.com/sneat-co/sportus/backend/dbo4sportus"
	"github.com/stretchr/testify/assert"
)

func TestDeleteWantedRequestValidate(t *testing.T) {
	for _, id := range []string{"", " "} {
		if err := (&DeleteWantedRequest{ID: id}).Validate(); err == nil {
			t.Errorf("ID %q should be invalid", id)
		}
	}
	if err := (&DeleteWantedRequest{ID: "wanted"}).Validate(); err != nil {
		t.Fatal(err)
	}
}

func TestCreateWantedRequestValidate(t *testing.T) {
	now := time.Now()
	newRequest := func() CreateWantedRequest {
		return CreateWantedRequest{Wanted: dbo4sportus.Wanted{Item: dbo4sportus.Item{
			UserID: "user1", Status: "active", DtCreated: now, DtUpdated: now,
		}}}
	}
	for name, mutate := range map[string]func(*CreateWantedRequest){
		"valid":                  func(*CreateWantedRequest) {},
		"missing_user":           func(r *CreateWantedRequest) { r.UserID = "" },
		"missing_status":         func(r *CreateWantedRequest) { r.Status = "" },
		"unknown_status":         func(r *CreateWantedRequest) { r.Status = "bogus" },
		"missing_dt_created":     func(r *CreateWantedRequest) { r.DtCreated = time.Time{} },
		"missing_dt_updated":     func(r *CreateWantedRequest) { r.DtUpdated = time.Time{} },
		"updated_before_created": func(r *CreateWantedRequest) { r.DtUpdated = now.Add(-time.Hour) },
	} {
		t.Run(name, func(t *testing.T) {
			r := newRequest()
			mutate(&r)
			if name == "valid" {
				assert.NoError(t, r.Validate())
			} else {
				assert.Error(t, r.Validate())
			}
		})
	}
}
