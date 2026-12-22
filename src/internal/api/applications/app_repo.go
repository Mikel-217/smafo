package applications

import (
	"context"

	"github.com/Mikel-217/smafo/internal/api/applications/structs"
)

type AppRepo interface {
	GetAppById(ctx context.Context, appId, langId uint) (structs.App, error)
	GetAllApps(ctx context.Context, langId uint) ([]structs.App, error)
}
