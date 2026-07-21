package dbo4sportus

import (
	"strings"
	"time"

	"github.com/sneat-co/sneat-go-core/models/dbmodels"
	"github.com/strongo/validation"
)

type SpotBrief struct {
	Title string `json:"title" firestore:"title"`
	GeoPoint
}

func (v SpotBrief) Validate() error {
	if strings.TrimSpace(v.Title) == "" {
		return validation.NewErrRecordIsMissingRequiredField("title")
	}
	return nil
}

type Spot struct {
	SpotBrief
	dbmodels.WithUserIDs
	CheckedIn int `json:"checkedIn" firestore:"checkedIn"`
}

func (v Spot) Validate() error { return v.SpotBrief.Validate() }

type SpotVisit struct {
	UserID       string    `json:"userID" firestore:"userID"`
	SpotID       string    `json:"spotID" firestore:"spotID"`
	CheckedInAt  time.Time `json:"checkedInAt" firestore:"checkedInAt"`
	CheckedOutAt time.Time `json:"checkedOutAt" firestore:"checkedOutAt"`
	Comment      string
}

func (v SpotVisit) Validate() error {
	if strings.TrimSpace(v.UserID) == "" {
		return validation.NewErrRecordIsMissingRequiredField("userID")
	}
	if strings.TrimSpace(v.SpotID) == "" {
		return validation.NewErrRecordIsMissingRequiredField("spotID")
	}
	if !v.CheckedOutAt.IsZero() && v.CheckedOutAt.Before(v.CheckedInAt) {
		return validation.NewErrBadRecordFieldValue("checkedOutAt", "is before CheckedInAt")
	}
	return nil
}
