package handler

import (
	"context"
	"net/http"
	"time"

	"github.com/Mikel-217/smafo/global"
	"github.com/Mikel-217/smafo/utils"
)

// Handels getting a language by id
func (h *LanguageHandler) HandleGettingLanguageById(w http.ResponseWriter, r *http.Request) {

	ctx, cancel := context.WithTimeout(r.Context(), 2*time.Second)

	defer cancel()

	id, err := utils.GetUIntPathParam(r, global.LANG_PATH_KEY)

	if err != nil {
		utils.RespondWithError(ctx, w, err, http.StatusBadRequest)
		return
	}

	lang, err := h.langService.GetLanguageById(ctx, id)

	if err != nil {
		utils.RespondWithError(ctx, w, err, http.StatusInternalServerError)
		return
	}

	utils.SerializeHttpRequest(ctx, w, http.StatusOK, lang)
}

// Handels getting all languages
func (h *LanguageHandler) HandleGettingAllLanguages(w http.ResponseWriter, r *http.Request) {

	ctx, cancel := context.WithTimeout(r.Context(), 2*time.Second)

	defer cancel()

	languages, err := h.langService.GetAllLanguages(ctx)

	if err != nil {
		utils.RespondWithError(ctx, w, err, http.StatusInternalServerError)
		return
	}

	utils.SerializeHttpRequest(ctx, w, http.StatusOK, languages)
}
