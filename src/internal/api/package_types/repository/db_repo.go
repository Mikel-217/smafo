package repository

import (
	"context"

	"github.com/Mikel-217/smafo/database"
	"github.com/Mikel-217/smafo/internal/api/package_types/structs"
)

type PackageTypeDbRepo struct {
	db *database.DbHandler
}

func CreateNewPackageTypeRepo(d *database.DbHandler) *PackageTypeDbRepo {
	return &PackageTypeDbRepo{
		db: d,
	}
}

func (p *PackageTypeDbRepo) GetPackageTypeById(ctx context.Context, id, langId uint) (structs.PackageType, error) {
	return p.db.QueryOne[structs.PackageType](ctx, "SELECT * FROM PackageTypes WHERE Id = ? AND LangId = ?;", []any{id, langId})
}

func (p *PackageTypeDbRepo) GetAllPackageTypes(ctx context.Context, langId uint) ([]structs.PackageType, error) {
	return p.db.QueryMany[structs.PackageType](ctx, "SELECT * FROM PackageTypes WHERE LangId = ?;", []any{langId})
}
