package services

import (
	"context"

	"github.com/Mikel-217/smafo/global"
	"github.com/Mikel-217/smafo/internal/language/repository"
	"github.com/Mikel-217/smafo/internal/language/structs"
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
		return structs.Language{}, global.ERR_ID_INVALID
	}

	return s.repo.GetLanguageById(ctx, id)
}

// Get all languages
func (s *LanguageService) GetAllLanguages(ctx context.Context) ([]structs.Language, error) {
	return s.repo.GetAllLanguges(ctx)
}
