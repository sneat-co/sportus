package facade4sportus

import (
	"context"
	"fmt"
	"reflect"
	"strings"

	"github.com/dal-go/dalgo/dal"
	dalrecord "github.com/dal-go/record"
	"github.com/sneat-co/sneat-go-core/facade"
	"github.com/sneat-co/sportus/backend/dbo4sportus"
	"github.com/strongo/validation"
)

type CreateWantedRequest struct{ dbo4sportus.Wanted }

func (v *CreateWantedRequest) Validate() error { return v.Wanted.Validate() }

func validateBrands(ctx context.Context, brands []string, db dal.DB) error {
	if len(brands) == 0 {
		return nil
	}
	records := make([]dalrecord.Record, len(brands))
	for i, brand := range brands {
		records[i] = dalrecord.NewRecord(dalrecord.NewKeyWithID("Brand", brand))
	}
	if err := db.GetMulti(ctx, records); err != nil {
		return fmt.Errorf("failed to check brands: %w", err)
	}
	for _, record := range records {
		if !record.Exists() {
			return fmt.Errorf("unknown brand: %s", record.Key().ID)
		}
	}
	return nil
}

var getSneatDB = facade.GetSneatDB

func CreateWanted(ctx facade.ContextWithUser, request CreateWantedRequest) (id string, err error) {
	userCtx := ctx.User()
	db, err := getSneatDB(ctx)
	if err != nil {
		return "", err
	}
	if err = validateBrands(ctx, request.Brands, db); err != nil {
		return "", err
	}
	err = db.RunReadwriteTransaction(ctx, func(ctx context.Context, tx dal.ReadwriteTransaction) error {
		record := dalrecord.NewRecordWithIncompleteKey(dbo4sportus.QuiverWantedCollection, reflect.String, &request.Wanted)
		request.UserID = userCtx.GetUserID()
		if err := tx.Insert(ctx, record); err != nil {
			return fmt.Errorf("failed to create wanted record: %w", err)
		}
		id = fmt.Sprintf("%v", record.Key().ID)
		return nil
	})
	return id, err
}

type DeleteWantedRequest struct{ ID string }

func (v *DeleteWantedRequest) Validate() error {
	if strings.TrimSpace(v.ID) == "" {
		return validation.NewErrRequestIsMissingRequiredField("id")
	}
	return nil
}

func DeleteWanted(ctx facade.ContextWithUser, request DeleteWantedRequest) error {
	db, err := getSneatDB(ctx)
	if err != nil {
		return err
	}
	userCtx := ctx.User()
	return db.RunReadwriteTransaction(ctx, func(ctx context.Context, tx dal.ReadwriteTransaction) error {
		key := dalrecord.NewKeyWithID(dbo4sportus.QuiverWantedCollection, request.ID)
		var wanted dbo4sportus.Wanted
		if err := tx.Get(ctx, dalrecord.NewRecordWithData(key, &wanted)); err != nil {
			return err
		}
		if wanted.UserID != userCtx.GetUserID() {
			return fmt.Errorf("wanted.UserID != userCtx.ContactID(): %s != %s", wanted.UserID, userCtx.GetUserID())
		}
		if err := tx.Delete(ctx, key); err != nil {
			return fmt.Errorf("failed to delete wanted record: %v", err)
		}
		return nil
	})
}
