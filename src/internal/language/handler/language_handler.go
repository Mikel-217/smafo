package handler

import (
	"github.com/Mikel-217/smafo/internal/language/services"
)

type LanguageHandler struct {
	langService *services.LanguageService
}

func CreateNewLanguageHandler(s *services.LanguageService) *LanguageHandler {
	return &LanguageHandler{
		langService: s,
	}
}
