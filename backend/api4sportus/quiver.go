package api4sportus

import (
	"net/http"

	"github.com/sneat-co/sneat-go-core/apicore"
	"github.com/sneat-co/sneat-go-core/apicore/verify"
	"github.com/sneat-co/sneat-go-core/extension"
	"github.com/sneat-co/sneat-go-core/httpserver"
	"github.com/sneat-co/sportus/backend/dbo4sportus"
	"github.com/sneat-co/sportus/backend/facade4sportus"
)

const (
	quiverPathPrefix       = "/v0/quiver/"
	quiverWantedPathPrefix = quiverPathPrefix + "wanted/"
)

func registerQuiverHandlers(handle extension.HTTPHandleFunc) {
	handle(http.MethodPost, quiverWantedPathPrefix+"create_wanted", createWantedItem)
	handle(http.MethodPut, quiverWantedPathPrefix+"update_wanted", updateWantedItem)
	handle(http.MethodDelete, quiverWantedPathPrefix+"delete_wanted", deleteWantedItem)
}

var (
	verifyRequestAndCreateUserContext = apicore.VerifyRequestAndCreateUserContext
	decodeRequestBody                 = apicore.DecodeRequestBody
	createWanted                      = facade4sportus.CreateWanted
	deleteWanted                      = facade4sportus.DeleteWanted
)

func createWantedItem(w http.ResponseWriter, r *http.Request) {
	ctx, err := verifyRequestAndCreateUserContext(w, r, verify.DefaultJsonWithAuthRequired)
	if err != nil {
		return
	}
	request := facade4sportus.CreateWantedRequest{Wanted: dbo4sportus.Wanted{}}
	if err := decodeRequestBody(w, r, &request); err != nil {
		return
	}
	id, err := createWanted(ctx, request)
	if err != nil {
		httpserver.HandleError(ctx, err, "createWantedItem", w, r)
		return
	}
	w.WriteHeader(http.StatusOK)
	_, _ = w.Write([]byte(id))
}

func updateWantedItem(w http.ResponseWriter, _ *http.Request) {
	w.WriteHeader(http.StatusNotImplemented)
}

func deleteWantedItem(w http.ResponseWriter, r *http.Request) {
	ctx, err := verifyRequestAndCreateUserContext(w, r, verify.DefaultJsonWithAuthRequired)
	if err != nil {
		return
	}
	request := facade4sportus.DeleteWantedRequest{ID: r.URL.Query().Get("id")}
	if err = deleteWanted(ctx, request); err != nil {
		httpserver.HandleError(ctx, err, "deleteWantedItem", w, r)
	}
	w.WriteHeader(http.StatusOK)
}
