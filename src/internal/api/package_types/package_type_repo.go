package packagetypes

import (
	"context"

	"github.com/Mikel-217/smafo/internal/api/package_types/structs"
)

type PackageTypeRepo interface {
	GetPackageTypeById(ctx context.Context, id, langId uint) (structs.PackageType, error)
	GetAllPackageTypes(ctx context.Context, langId uint) ([]structs.PackageType, error)
}
