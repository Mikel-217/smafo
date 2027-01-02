package repository

import (
	"context"

	"github.com/Mikel-217/smafo/database"
	"github.com/Mikel-217/smafo/internal/api/auth/structs"
)

type UserDbRepo struct {
	db *database.DbHandler
}

func CreateNewUserDbRepo(d *database.DbHandler) *UserDbRepo {
	return &UserDbRepo{
		db: d,
	}
}

func (a *UserDbRepo) GetUserById(ctx context.Context, userId uint) (structs.User, error) {

	user, err := a.db.QueryOne[structs.User](ctx, "SELECT * FROM User WHERE Id = ?;", []any{userId})

	if err != nil {
		return structs.User{}, err
	}

	return user, nil
}

func (a *UserDbRepo) CreateUser(ctx context.Context, user structs.User) error {

	if _, err := a.db.ExectuteSql(ctx, "INSERT INTO User() VALUES(DEFAULT, ?, ?, ?);", user.ToDbArgs()); err != nil {
		return err
	}

	return nil
}
