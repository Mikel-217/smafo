package repository

import (
	"context"

	"github.com/Mikel-217/smafo/database"
	"github.com/Mikel-217/smafo/internal/language/structs"
)

// TODO (MK)

type LanguageDbRepo struct {
	db *database.DbHandler
}

func CreateNewLanguageDbRepo(d *database.DbHandler) *LanguageDbRepo {
	return &LanguageDbRepo{
		db: d,
	}
}

func (l *LanguageDbRepo) GetLanguageById(ctx context.Context, id uint) (structs.Language, error) {
	return l.db.QueryOne[structs.Language](ctx, "SELECT * FROM Languages WHERE Id = ?;", []any{id})
}

func (l *LanguageDbRepo) GetAllLanguges(ctx context.Context) ([]structs.Language, error) {
	return l.db.QueryMany[structs.Language](ctx, "SELECT * FROM Languages;", []any{})
}
