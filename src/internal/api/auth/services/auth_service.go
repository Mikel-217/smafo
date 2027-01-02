package services

import (
	"net/http"

	"github.com/Mikel-217/smafo/internal/api/auth"
	"github.com/Mikel-217/smafo/internal/api/auth/structs"
)

type AuthService struct {
	repo auth.AuthRepo
}

func CreateNewAuthService(r auth.AuthRepo) *AuthService {
	return &AuthService{
		repo: r,
	}
}

func (a *AuthService) CreateNewToken() (http.Cookie, error)

func (a *AuthService) ValidateToken(token structs.AuthToken) error
