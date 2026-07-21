package dbo4sportus

import (
	"fmt"
	"strings"
	"time"

	"github.com/strongo/validation"
)

type PriceRange struct{ PriceMin, PriceMax int }
type LengthRange struct{ LengthMin, LengthMax int }
type WidthRange struct{ WidthMin, WidthMax int }
type WeightRange struct{ WeightMin, WeightMax int }
type SizeRange struct{ SizeMin, SizeMax int }
type YearRange struct{ YearMin, YearMax int }
type RepairsRange struct{ RepairsMin, RepairsMax int }
type PinholesRange struct{ PinholesMin, PinholesMax int }

// Item contains the common metadata for a Sportus item.
type Item struct {
	UserID    string    `json:"userID" firestore:"userID"`
	Status    string    `json:"status" firestore:"status"`
	DtCreated time.Time `json:"dtCreated" firestore:"dtCreated"`
	DtUpdated time.Time `json:"dtUpdated" firestore:"dtUpdated"`
}

func (v Item) Validate() error {
	if strings.TrimSpace(v.UserID) == "" {
		return validation.NewErrRecordIsMissingRequiredField("userID")
	}
	if v.DtCreated.IsZero() {
		return validation.NewErrRecordIsMissingRequiredField("dtCreated")
	}
	if v.DtUpdated.IsZero() {
		return validation.NewErrRecordIsMissingRequiredField("dtUpdated")
	}
	if v.DtUpdated.Before(v.DtCreated) {
		return validation.NewErrBadRecordFieldValue("dtUpdated", "is before dtCreated")
	}
	if strings.TrimSpace(v.Status) != v.Status {
		return validation.NewErrBadRecordFieldValue("status", fmt.Sprintf("unknown value: %s", v.Status))
	}
	switch v.Status {
	case "":
		return validation.NewErrRecordIsMissingRequiredField("status")
	case "active", "deleted":
		return nil
	default:
		return validation.NewErrBadRecordFieldValue("status", "unknown value: "+v.Status)
	}
}

type Location struct {
	Location []string
	GeoPoint
}
