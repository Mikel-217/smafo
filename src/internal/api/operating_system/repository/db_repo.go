package repository

import (
	"context"

	"github.com/Mikel-217/smafo/database"
	"github.com/Mikel-217/smafo/internal/api/operating_system/structs"
)

type OsDbRepo struct {
	db *database.DbHandler
}

func CreateNewOsDbRepo(d *database.DbHandler) *OsDbRepo {
	return &OsDbRepo{
		db: d,
	}
}

func (o *OsDbRepo) GetOsById(ctx context.Context, id uint) (structs.OperatingSystem, error) {
	return o.db.QueryOne[structs.OperatingSystem](ctx, "SELECT * FROM OsType WHERE Id = ?;", []any{id})
}

func (o *OsDbRepo) GetOsByName(ctx context.Context, name string) (structs.OperatingSystem, error) {
	return o.db.QueryOne[structs.OperatingSystem](ctx, "SELECT * FROM OsType WHERE Name = ?;", []any{name})
}

func (o *OsDbRepo) GetAllOs(ctx context.Context) ([]structs.OperatingSystem, error) {
	return o.db.QueryMany[structs.OperatingSystem](ctx, "SELECT * FROM OsType;", []any{})
}
