package handler

import "github.com/Mikel-217/smafo/internal/api/package_types/services"

type PackageTypeHandler struct {
	service *services.PackageTypeService
}

func CreateNewPackageTypeHandler(s *services.PackageTypeService) *PackageTypeHandler {
	return &PackageTypeHandler{
		service: s,
	}
}
