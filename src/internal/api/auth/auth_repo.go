package auth

import (
	"context"

	"github.com/Mikel-217/smafo/internal/api/auth/structs"
)

type UserRepo interface {
	GetUserById(ctx context.Context, userId uint) (structs.User, error)
	CreateUser(ctx context.Context, user structs.User) error
}

type AuthRepo interface {
	GetToken(ctx context.Context, userId uint) (structs.AuthToken, error)
	CreateToken(ctx context.Context, userId uint, token structs.AuthToken) error
	DeleteToken(ctx context.Context, userId uint) error
}
