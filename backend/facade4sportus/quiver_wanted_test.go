package facade4sportus

import (
	"context"
	"errors"
	"fmt"
	"testing"
	"time"

	"github.com/dal-go/dalgo/dal"
	dalrecord "github.com/dal-go/record"
	"github.com/sneat-co/sneat-go-core/facade"
	"github.com/sneat-co/sportus/backend/dbo4sportus"
	"github.com/stretchr/testify/assert"
)

type mockDB struct {
	dal.DB
	getMultiFunc func(ctx context.Context, records []dalrecord.Record) error
	runRWTxFunc  func(ctx context.Context, f func(ctx context.Context, tx dal.ReadwriteTransaction) error, options ...dal.TransactionOption) error
}

func (m mockDB) GetMulti(ctx context.Context, records []dalrecord.Record) error {
	if m.getMultiFunc != nil {
		return m.getMultiFunc(ctx, records)
	}
	return nil
}

func (m mockDB) RunReadwriteTransaction(ctx context.Context, f func(ctx context.Context, tx dal.ReadwriteTransaction) error, options ...dal.TransactionOption) error {
	if m.runRWTxFunc != nil {
		return m.runRWTxFunc(ctx, f, options...)
	}
	return nil
}

type mockTx struct {
	dal.ReadwriteTransaction
	insertFunc func(ctx context.Context, record dalrecord.Record, options ...dal.InsertOption) error
	getFunc    func(ctx context.Context, record dalrecord.Record) error
	deleteFunc func(ctx context.Context, key *dalrecord.Key) error
}

func (m mockTx) Insert(ctx context.Context, record dalrecord.Record, options ...dal.InsertOption) error {
	if m.insertFunc != nil {
		return m.insertFunc(ctx, record, options...)
	}
	return nil
}

func (m mockTx) Get(ctx context.Context, record dalrecord.Record) error {
	if m.getFunc != nil {
		return m.getFunc(ctx, record)
	}
	return nil
}

func (m mockTx) Delete(ctx context.Context, key *dalrecord.Key) error {
	if m.deleteFunc != nil {
		return m.deleteFunc(ctx, key)
	}
	return nil
}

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

func TestValidateBrands(t *testing.T) {
	ctx := context.Background()

	t.Run("empty_brands", func(t *testing.T) {
		err := validateBrands(ctx, nil, mockDB{})
		assert.NoError(t, err)
	})

	t.Run("db_get_multi_error", func(t *testing.T) {
		db := mockDB{
			getMultiFunc: func(ctx context.Context, records []dalrecord.Record) error {
				return errors.New("get_multi_err")
			},
		}
		err := validateBrands(ctx, []string{"Brand1"}, db)
		assert.Error(t, err)
		assert.Contains(t, err.Error(), "failed to check brands")
	})

	t.Run("brand_not_exists", func(t *testing.T) {
		db := mockDB{
			getMultiFunc: func(ctx context.Context, records []dalrecord.Record) error {
				records[0].SetError(dalrecord.ErrRecordNotFound)
				return nil
			},
		}
		err := validateBrands(ctx, []string{"UnknownBrand"}, db)
		assert.Error(t, err)
		assert.Contains(t, err.Error(), "unknown brand: UnknownBrand")
	})

	t.Run("all_brands_exist", func(t *testing.T) {
		db := mockDB{
			getMultiFunc: func(ctx context.Context, records []dalrecord.Record) error {
				for _, r := range records {
					r.SetError(nil)
				}
				return nil
			},
		}
		err := validateBrands(ctx, []string{"BrandA", "BrandB"}, db)
		assert.NoError(t, err)
	})
}

func TestCreateWanted(t *testing.T) {
	ctx := facade.NewContextWithUserID(context.Background(), "user123")

	t.Run("get_sneat_db_error", func(t *testing.T) {
		origDB := getSneatDB
		defer func() { getSneatDB = origDB }()
		getSneatDB = func(ctx context.Context) (dal.DB, error) {
			return nil, errors.New("db_err")
		}

		_, err := CreateWanted(ctx, CreateWantedRequest{})
		assert.Error(t, err)
	})

	t.Run("validate_brands_error", func(t *testing.T) {
		origDB := getSneatDB
		defer func() { getSneatDB = origDB }()
		db := mockDB{
			getMultiFunc: func(ctx context.Context, records []dalrecord.Record) error {
				return errors.New("db_fail")
			},
		}
		getSneatDB = func(ctx context.Context) (dal.DB, error) {
			return db, nil
		}

		req := CreateWantedRequest{
			Wanted: dbo4sportus.Wanted{
				Brands: []string{"UnknownBrand"},
			},
		}
		_, err := CreateWanted(ctx, req)
		assert.Error(t, err)
	})

	t.Run("insert_error", func(t *testing.T) {
		origDB := getSneatDB
		defer func() { getSneatDB = origDB }()
		tx := mockTx{
			insertFunc: func(ctx context.Context, record dalrecord.Record, options ...dal.InsertOption) error {
				return errors.New("insert_fail")
			},
		}
		db := mockDB{
			runRWTxFunc: func(ctx context.Context, f func(ctx context.Context, tx dal.ReadwriteTransaction) error, options ...dal.TransactionOption) error {
				return f(ctx, tx)
			},
		}
		getSneatDB = func(ctx context.Context) (dal.DB, error) {
			return db, nil
		}

		_, err := CreateWanted(ctx, CreateWantedRequest{})
		assert.Error(t, err)
		assert.Contains(t, err.Error(), "failed to create wanted record")
	})

	t.Run("success", func(t *testing.T) {
		origDB := getSneatDB
		defer func() { getSneatDB = origDB }()
		tx := mockTx{
			insertFunc: func(ctx context.Context, record dalrecord.Record, options ...dal.InsertOption) error {
				record.Key().ID = "wanted_abc"
				return nil
			},
		}
		db := mockDB{
			runRWTxFunc: func(ctx context.Context, f func(ctx context.Context, tx dal.ReadwriteTransaction) error, options ...dal.TransactionOption) error {
				return f(ctx, tx)
			},
		}
		getSneatDB = func(ctx context.Context) (dal.DB, error) {
			return db, nil
		}

		id, err := CreateWanted(ctx, CreateWantedRequest{})
		assert.NoError(t, err)
		assert.Equal(t, "wanted_abc", id)
	})
}

func TestDeleteWanted(t *testing.T) {
	ctx := facade.NewContextWithUserID(context.Background(), "user123")

	t.Run("get_sneat_db_error", func(t *testing.T) {
		origDB := getSneatDB
		defer func() { getSneatDB = origDB }()
		getSneatDB = func(ctx context.Context) (dal.DB, error) {
			return nil, errors.New("db_err")
		}

		err := DeleteWanted(ctx, DeleteWantedRequest{ID: "w1"})
		assert.Error(t, err)
	})

	t.Run("tx_get_error", func(t *testing.T) {
		origDB := getSneatDB
		defer func() { getSneatDB = origDB }()
		tx := mockTx{
			getFunc: func(ctx context.Context, record dalrecord.Record) error {
				return errors.New("get_fail")
			},
		}
		db := mockDB{
			runRWTxFunc: func(ctx context.Context, f func(ctx context.Context, tx dal.ReadwriteTransaction) error, options ...dal.TransactionOption) error {
				return f(ctx, tx)
			},
		}
		getSneatDB = func(ctx context.Context) (dal.DB, error) {
			return db, nil
		}

		err := DeleteWanted(ctx, DeleteWantedRequest{ID: "w1"})
		assert.Error(t, err)
	})

	t.Run("user_mismatch_error", func(t *testing.T) {
		origDB := getSneatDB
		defer func() { getSneatDB = origDB }()
		tx := mockTx{
			getFunc: func(ctx context.Context, record dalrecord.Record) error {
				data := record.Data().(*dbo4sportus.Wanted)
				data.UserID = "different_user"
				return nil
			},
		}
		db := mockDB{
			runRWTxFunc: func(ctx context.Context, f func(ctx context.Context, tx dal.ReadwriteTransaction) error, options ...dal.TransactionOption) error {
				return f(ctx, tx)
			},
		}
		getSneatDB = func(ctx context.Context) (dal.DB, error) {
			return db, nil
		}

		err := DeleteWanted(ctx, DeleteWantedRequest{ID: "w1"})
		assert.Error(t, err)
		assert.Contains(t, err.Error(), "wanted.UserID != userCtx.ContactID()")
	})

	t.Run("delete_error", func(t *testing.T) {
		origDB := getSneatDB
		defer func() { getSneatDB = origDB }()
		tx := mockTx{
			getFunc: func(ctx context.Context, record dalrecord.Record) error {
				data := record.Data().(*dbo4sportus.Wanted)
				data.UserID = "user123"
				return nil
			},
			deleteFunc: func(ctx context.Context, key *dalrecord.Key) error {
				return errors.New("delete_fail")
			},
		}
		db := mockDB{
			runRWTxFunc: func(ctx context.Context, f func(ctx context.Context, tx dal.ReadwriteTransaction) error, options ...dal.TransactionOption) error {
				return f(ctx, tx)
			},
		}
		getSneatDB = func(ctx context.Context) (dal.DB, error) {
			return db, nil
		}

		err := DeleteWanted(ctx, DeleteWantedRequest{ID: "w1"})
		assert.Error(t, err)
		assert.Contains(t, err.Error(), "failed to delete wanted record")
	})

	t.Run("success", func(t *testing.T) {
		origDB := getSneatDB
		defer func() { getSneatDB = origDB }()
		deletedKey := ""
		tx := mockTx{
			getFunc: func(ctx context.Context, record dalrecord.Record) error {
				data := record.Data().(*dbo4sportus.Wanted)
				data.UserID = "user123"
				return nil
			},
			deleteFunc: func(ctx context.Context, key *dalrecord.Key) error {
				deletedKey = fmt.Sprintf("%v", key.ID)
				return nil
			},
		}
		db := mockDB{
			runRWTxFunc: func(ctx context.Context, f func(ctx context.Context, tx dal.ReadwriteTransaction) error, options ...dal.TransactionOption) error {
				return f(ctx, tx)
			},
		}
		getSneatDB = func(ctx context.Context) (dal.DB, error) {
			return db, nil
		}

		err := DeleteWanted(ctx, DeleteWantedRequest{ID: "w1"})
		assert.NoError(t, err)
		assert.Equal(t, "w1", deletedKey)
	})
}
