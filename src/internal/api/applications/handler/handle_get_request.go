package handler

import (
	"context"
	"net/http"

	"github.com/Mikel-217/smafo/global"
	"github.com/Mikel-217/smafo/utils"
)

func (a *AppHandler) HandleGettingAppById(w http.ResponseWriter, r *http.Request) {

	ctx, cancel := context.WithTimeout(r.Context(), global.REQUEST_TIMEOUT)

	defer cancel()

	appId, err := utils.GetUIntPathParam(r, global.APP_PATH_KEY)

	if err != nil {
		utils.RespondWithError(ctx, w, err, http.StatusBadRequest)
		return
	}

	langId, err := utils.GetUIntPathParam(r, global.LANG_PATH_KEY)

	if err != nil {
		utils.RespondWithError(ctx, w, err, http.StatusBadRequest)
		return
	}

	app, err := a.service.GetAppById(ctx, appId, langId)

	if err != nil {
		utils.RespondWithError(ctx, w, err, http.StatusInternalServerError)
		return
	}

	utils.RespondWithJson(ctx, w, http.StatusOK, app)
}

func (a *AppHandler) HandleGettingAllApps(w http.ResponseWriter, r *http.Request) {

	ctx, cancel := context.WithTimeout(r.Context(), global.REQUEST_TIMEOUT)

	defer cancel()

	langId, err := utils.GetUIntPathParam(r, global.LANG_PATH_KEY)

	if err != nil {
		utils.RespondWithError(ctx, w, err, http.StatusBadRequest)
		return
	}

	apps, err := a.service.GetAllApps(ctx, langId)

	if err != nil {
		utils.RespondWithError(ctx, w, err, http.StatusInternalServerError)
		return
	}

	utils.RespondWithJson(ctx, w, http.StatusOK, apps)
}
