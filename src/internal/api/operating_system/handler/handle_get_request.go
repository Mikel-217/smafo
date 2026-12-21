package handler

import (
	"context"
	"net/http"

	"github.com/Mikel-217/smafo/global"
	"github.com/Mikel-217/smafo/utils"
)

func (o *OsHandler) HandleGettingOsById(w http.ResponseWriter, r *http.Request) {

	ctx, cancel := context.WithTimeout(r.Context(), global.REQUEST_TIMEOUT)

	defer cancel()

	osId, err := utils.GetUIntPathParam(r, global.OS_PATH_KEY)

	if err != nil {
		utils.RespondWithError(ctx, w, err, http.StatusBadRequest)
		return
	}

	operatingsys, err := o.service.GetOsById(ctx, osId)

	if err != nil {
		utils.RespondWithError(ctx, w, err, http.StatusInternalServerError)
		return
	}

	utils.RespondWithJson(ctx, w, http.StatusOK, operatingsys)
}

func (o *OsHandler) HandleGettingOsByName(w http.ResponseWriter, r *http.Request) {

	ctx, cancel := context.WithTimeout(r.Context(), global.REQUEST_TIMEOUT)

	defer cancel()

	osName, err := utils.GetPathParam(r, global.OS_PATH_KEY_NAME)

	if err != nil {
		utils.RespondWithError(ctx, w, err, http.StatusBadRequest)
		return
	}

	operatingsys, err := o.service.GetOsByName(ctx, osName)

	if err != nil {
		utils.RespondWithError(ctx, w, err, http.StatusInternalServerError)
		return
	}

	utils.RespondWithJson(ctx, w, http.StatusOK, operatingsys)
}

func (o *OsHandler) HandleGettingAllOs(w http.ResponseWriter, r *http.Request) {

	ctx, cancel := context.WithTimeout(r.Context(), global.REQUEST_TIMEOUT)

	defer cancel()

	operatingsys, err := o.service.GetAllOs(ctx)

	if err != nil {
		utils.RespondWithError(ctx, w, err, http.StatusInternalServerError)
		return
	}

	utils.RespondWithJson(ctx, w, http.StatusOK, operatingsys)
}
