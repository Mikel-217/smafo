package services

import (
	"context"

	globalerrors "github.com/Mikel-217/smafo/global/errors"
	"github.com/Mikel-217/smafo/internal/api/language/repository"
	"github.com/Mikel-217/smafo/internal/api/language/structs"
)

type LanguageService struct {
	repo *repository.LanguageDbRepo
}

func CreateNewLanguageService(r *repository.LanguageDbRepo) *LanguageService {
	return &LanguageService{
		repo: r,
	}
}

// Get a language by id
func (s *LanguageService) GetLanguageById(ctx context.Context, id uint) (structs.Language, error) {

	if id == 0 {
		return structs.Language{}, globalerrors.ERR_ID_INVALID
	}

	return s.repo.GetLanguageById(ctx, id)
}

// Get all languages
func (s *LanguageService) GetAllLanguages(ctx context.Context) ([]structs.Language, error) {
	return s.repo.GetAllLanguges(ctx)
}
