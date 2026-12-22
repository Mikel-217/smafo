package handler

import "github.com/Mikel-217/smafo/internal/api/applications/services"

type AppHandler struct {
	service *services.AppService
}

func CreateNewAppHandler(s *services.AppService) *AppHandler {
	return &AppHandler{
		service: s,
	}
}
