package respository

import (
	"context"

	"github.com/Mikel-217/smafo/database"
	"github.com/Mikel-217/smafo/internal/api/applications/structs"
)

type AppDbRepo struct {
	db *database.DbHandler
}

func CreateNewAppDbRepo(d *database.DbHandler) *AppDbRepo {
	return &AppDbRepo{
		db: d,
	}
}

func (a *AppDbRepo) GetAppById(ctx context.Context, appId, langId uint) (structs.App, error) {
	return a.db.QueryOne[structs.App](ctx, "SELECT * FROM Apps WHERE Id = ? AND LangId = ?;", []any{appId, langId})
}

func (a *AppDbRepo) GetAllApps(ctx context.Context, langId uint) ([]structs.App, error) {
	return a.db.QueryMany[structs.App](ctx, "SELECT * FROM Apps WHERE LangId = ?;", []any{langId})
}
