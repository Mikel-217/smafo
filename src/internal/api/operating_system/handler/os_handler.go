package handler

import "github.com/Mikel-217/smafo/internal/api/operating_system/services"

type OsHandler struct {
	service *services.OsService
}

func CreateNewOsHandler(s *services.OsService) *OsHandler {
	return &OsHandler{
		service: s,
	}
}
