package services

import (
	"context"

	globalerrors "github.com/Mikel-217/smafo/global/errors"
	operatingsystem "github.com/Mikel-217/smafo/internal/api/operating_system"
	"github.com/Mikel-217/smafo/internal/api/operating_system/structs"
)

type OsService struct {
	repo operatingsystem.OsRepo
}

func CreateNewOsService(r operatingsystem.OsRepo) *OsService {
	return &OsService{
		repo: r,
	}
}

func (o *OsService) GetOsById(ctx context.Context, id uint) (structs.OperatingSystem, error) {

	if id == 0 {
		return structs.OperatingSystem{}, globalerrors.ERR_ID_INVALID
	}

	return o.repo.GetOsById(ctx, id)
}

func (o *OsService) GetOsByName(ctx context.Context, name string) (structs.OperatingSystem, error) {

	if name == "" {
		return structs.OperatingSystem{}, globalerrors.ERR_STRING_EMPTY
	}

	return o.repo.GetOsByName(ctx, name)
}

func (o *OsService) GetAllOs(ctx context.Context) ([]structs.OperatingSystem, error) {
	return o.repo.GetAllOs(ctx)
}
