package handler

import (
	"context"
	"net/http"

	"github.com/Mikel-217/smafo/global"
	"github.com/Mikel-217/smafo/utils"
)

func (p *PackageTypeHandler) HandleGettingPackageTypeById(w http.ResponseWriter, r *http.Request) {

	ctx, cancel := context.WithTimeout(r.Context(), global.REQUEST_TIMEOUT)

	defer cancel()

	packageId, err := utils.GetUIntPathParam(r, global.PACKAGE_TYPE_PATH_KEY)

	if err != nil {
		utils.RespondWithError(ctx, w, err, http.StatusBadRequest)
		return
	}

	langId, err := utils.GetUIntPathParam(r, global.LANG_PATH_KEY)

	if err != nil {
		utils.RespondWithError(ctx, w, err, http.StatusBadRequest)
		return
	}

	packageType, err := p.service.GetPackageTypeById(ctx, packageId, langId)

	if err != nil {
		utils.RespondWithError(ctx, w, err, http.StatusInternalServerError)
		return
	}

	utils.SerializeHttpRequest(ctx, w, http.StatusOK, packageType)
}

func (p *PackageTypeHandler) HandleGettingAllPackageTypes(w http.ResponseWriter, r *http.Request) {

	ctx, cancel := context.WithTimeout(r.Context(), global.REQUEST_TIMEOUT)

	defer cancel()

	langId, err := utils.GetUIntPathParam(r, global.LANG_PATH_KEY)

	if err != nil {
		utils.RespondWithError(ctx, w, err, http.StatusBadRequest)
		return
	}

	packageTypes, err := p.service.GetAllPackageTypes(ctx, langId)

	if err != nil {
		utils.RespondWithError(ctx, w, err, http.StatusInternalServerError)
		return
	}

	utils.SerializeHttpRequest(ctx, w, http.StatusOK, packageTypes)
}
