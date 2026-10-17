package api4sportus

import (
	"context"
	"errors"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/sneat-co/sneat-go-core/apicore/verify"
	"github.com/sneat-co/sneat-go-core/facade"
	"github.com/sneat-co/sportus/backend/facade4sportus"
	"github.com/stretchr/testify/assert"
)

func TestRegisterRoutes(t *testing.T) {
	t.Run("panic_on_nil_handle", func(t *testing.T) {
		defer func() {
			if r := recover(); r == nil {
				t.Error("RegisterRoutes(nil) should panic")
			}
		}()
		RegisterRoutes(nil)
	})

	t.Run("registers_handlers", func(t *testing.T) {
		handlers := make(map[string]http.HandlerFunc)
		RegisterRoutes(func(method, path string, handler http.HandlerFunc) {
			handlers[method+" "+path] = handler
		})

		assert.Contains(t, handlers, "POST /v0/spot_buddies/spots/join_spot")
		assert.Contains(t, handlers, "POST /v0/spot_buddies/spots/leave_spot")
		assert.Contains(t, handlers, "POST /v0/spot_buddies/spots/rsvp_to_spot")
		assert.Contains(t, handlers, "POST /v0/spot_buddies/spots/checkin_to_spot")
		assert.Contains(t, handlers, "POST /v0/spot_buddies/spots/checkout_to_spot")
		assert.Contains(t, handlers, "POST /v0/quiver/wanted/create_wanted")
		assert.Contains(t, handlers, "PUT /v0/quiver/wanted/update_wanted")
		assert.Contains(t, handlers, "DELETE /v0/quiver/wanted/delete_wanted")
	})
}

func TestSpotHandlers(t *testing.T) {
	handlers := []struct {
		name string
		fn   http.HandlerFunc
	}{
		{"joinSpot", joinSpot},
		{"leaveSpot", leaveSpot},
		{"rsvpToSpot", rsvpToSpot},
		{"checkinToSpot", checkinToSpot},
		{"checkoutFromSpot", checkoutFromSpot},
	}

	for _, h := range handlers {
		t.Run(h.name, func(t *testing.T) {
			rec := httptest.NewRecorder()
			req := httptest.NewRequest(http.MethodPost, "/", nil)
			h.fn(rec, req)
			assert.Equal(t, http.StatusNotImplemented, rec.Code)
		})
	}
}

func TestUpdateWantedItem(t *testing.T) {
	rec := httptest.NewRecorder()
	req := httptest.NewRequest(http.MethodPut, "/", nil)
	updateWantedItem(rec, req)
	assert.Equal(t, http.StatusNotImplemented, rec.Code)
}

func TestCreateWantedItem(t *testing.T) {
	t.Run("verify_error", func(t *testing.T) {
		origVerify := verifyRequestAndCreateUserContext
		defer func() { verifyRequestAndCreateUserContext = origVerify }()
		verifyRequestAndCreateUserContext = func(w http.ResponseWriter, r *http.Request, req verify.RequestOptions) (facade.ContextWithUser, error) {
			return nil, errors.New("verify_err")
		}

		rec := httptest.NewRecorder()
		req := httptest.NewRequest(http.MethodPost, "/", nil)
		createWantedItem(rec, req)
		assert.Equal(t, http.StatusOK, rec.Code) // nothing written, default 200 on empty recorder
	})

	t.Run("decode_error", func(t *testing.T) {
		origVerify := verifyRequestAndCreateUserContext
		origDecode := decodeRequestBody
		defer func() {
			verifyRequestAndCreateUserContext = origVerify
			decodeRequestBody = origDecode
		}()
		verifyRequestAndCreateUserContext = func(w http.ResponseWriter, r *http.Request, req verify.RequestOptions) (facade.ContextWithUser, error) {
			return facade.NewContextWithUserID(context.Background(), "u1"), nil
		}
		decodeRequestBody = func(w http.ResponseWriter, r *http.Request, request facade.Request) error {
			return errors.New("decode_err")
		}

		rec := httptest.NewRecorder()
		req := httptest.NewRequest(http.MethodPost, "/", nil)
		createWantedItem(rec, req)
	})

	t.Run("create_wanted_error", func(t *testing.T) {
		origVerify := verifyRequestAndCreateUserContext
		origDecode := decodeRequestBody
		origCreate := createWanted
		defer func() {
			verifyRequestAndCreateUserContext = origVerify
			decodeRequestBody = origDecode
			createWanted = origCreate
		}()
		verifyRequestAndCreateUserContext = func(w http.ResponseWriter, r *http.Request, req verify.RequestOptions) (facade.ContextWithUser, error) {
			return facade.NewContextWithUserID(context.Background(), "u1"), nil
		}
		decodeRequestBody = func(w http.ResponseWriter, r *http.Request, request facade.Request) error {
			return nil
		}
		createWanted = func(ctx facade.ContextWithUser, request facade4sportus.CreateWantedRequest) (string, error) {
			return "", errors.New("create_fail")
		}

		rec := httptest.NewRecorder()
		req := httptest.NewRequest(http.MethodPost, "/", nil)
		createWantedItem(rec, req)
		assert.Equal(t, http.StatusInternalServerError, rec.Code)
	})

	t.Run("create_wanted_success", func(t *testing.T) {
		origVerify := verifyRequestAndCreateUserContext
		origDecode := decodeRequestBody
		origCreate := createWanted
		defer func() {
			verifyRequestAndCreateUserContext = origVerify
			decodeRequestBody = origDecode
			createWanted = origCreate
		}()
		verifyRequestAndCreateUserContext = func(w http.ResponseWriter, r *http.Request, req verify.RequestOptions) (facade.ContextWithUser, error) {
			return facade.NewContextWithUserID(context.Background(), "u1"), nil
		}
		decodeRequestBody = func(w http.ResponseWriter, r *http.Request, request facade.Request) error {
			return nil
		}
		createWanted = func(ctx facade.ContextWithUser, request facade4sportus.CreateWantedRequest) (string, error) {
			return "new_id_123", nil
		}

		rec := httptest.NewRecorder()
		req := httptest.NewRequest(http.MethodPost, "/", nil)
		createWantedItem(rec, req)
		assert.Equal(t, http.StatusOK, rec.Code)
		assert.Equal(t, "new_id_123", rec.Body.String())
	})
}

func TestDeleteWantedItem(t *testing.T) {
	t.Run("verify_error", func(t *testing.T) {
		origVerify := verifyRequestAndCreateUserContext
		defer func() { verifyRequestAndCreateUserContext = origVerify }()
		verifyRequestAndCreateUserContext = func(w http.ResponseWriter, r *http.Request, req verify.RequestOptions) (facade.ContextWithUser, error) {
			return nil, errors.New("verify_err")
		}

		rec := httptest.NewRecorder()
		req := httptest.NewRequest(http.MethodDelete, "/?id=w1", nil)
		deleteWantedItem(rec, req)
	})

	t.Run("delete_wanted_error", func(t *testing.T) {
		origVerify := verifyRequestAndCreateUserContext
		origDelete := deleteWanted
		defer func() {
			verifyRequestAndCreateUserContext = origVerify
			deleteWanted = origDelete
		}()
		verifyRequestAndCreateUserContext = func(w http.ResponseWriter, r *http.Request, req verify.RequestOptions) (facade.ContextWithUser, error) {
			return facade.NewContextWithUserID(context.Background(), "u1"), nil
		}
		deleteWanted = func(ctx facade.ContextWithUser, request facade4sportus.DeleteWantedRequest) error {
			return errors.New("delete_fail")
		}

		rec := httptest.NewRecorder()
		req := httptest.NewRequest(http.MethodDelete, "/?id=w1", nil)
		deleteWantedItem(rec, req)
	})

	t.Run("delete_wanted_success", func(t *testing.T) {
		origVerify := verifyRequestAndCreateUserContext
		origDelete := deleteWanted
		defer func() {
			verifyRequestAndCreateUserContext = origVerify
			deleteWanted = origDelete
		}()
		verifyRequestAndCreateUserContext = func(w http.ResponseWriter, r *http.Request, req verify.RequestOptions) (facade.ContextWithUser, error) {
			return facade.NewContextWithUserID(context.Background(), "u1"), nil
		}
		deleteWanted = func(ctx facade.ContextWithUser, request facade4sportus.DeleteWantedRequest) error {
			return nil
		}

		rec := httptest.NewRecorder()
		req := httptest.NewRequest(http.MethodDelete, "/?id=w1", nil)
		deleteWantedItem(rec, req)
		assert.Equal(t, http.StatusOK, rec.Code)
	})
}
