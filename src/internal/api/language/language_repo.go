package language

import (
	"context"

	"github.com/Mikel-217/smafo/internal/api/language/structs"
)

type LanguageRepo interface {
	GetLanguageById(ctx context.Context, id uint) (structs.Language, error)
	GetAllLanguges(ctx context.Context) ([]structs.Language, error)
}
