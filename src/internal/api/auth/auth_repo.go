package auth

import (
	"context"

	"github.com/Mikel-217/smafo/internal/api/auth/structs"
)

type AuthRepo interface {
	GetUserById(ctx context.Context, userId uint) (structs.User, error)
	CreateUser(ctx context.Context, user structs.User) error
}
