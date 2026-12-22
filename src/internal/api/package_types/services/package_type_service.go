package services

import (
	"context"

	globalerrors "github.com/Mikel-217/smafo/global/errors"
	packagetypes "github.com/Mikel-217/smafo/internal/api/package_types"
	"github.com/Mikel-217/smafo/internal/api/package_types/structs"
)

type PackageTypeService struct {
	repo packagetypes.PackageTypeRepo
}

func CreateNewPackageTypeService(r packagetypes.PackageTypeRepo) *PackageTypeService {
	return &PackageTypeService{
		repo: r,
	}
}

func (p *PackageTypeService) GetPackageTypeById(ctx context.Context, id, langId uint) (structs.PackageType, error) {

	if id == 0 || langId == 0 {
		return structs.PackageType{}, globalerrors.ERR_ID_INVALID
	}

	return p.repo.GetPackageTypeById(ctx, id, langId)
}

func (p *PackageTypeService) GetAllPackageTypes(ctx context.Context, langId uint) ([]structs.PackageType, error) {

	if langId == 0 {
		return []structs.PackageType{}, globalerrors.ERR_ID_INVALID
	}

	return p.repo.GetAllPackageTypes(ctx, langId)
}
