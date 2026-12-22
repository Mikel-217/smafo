package services

import (
	"context"

	globalerrors "github.com/Mikel-217/smafo/global/errors"
	"github.com/Mikel-217/smafo/internal/api/applications"
	"github.com/Mikel-217/smafo/internal/api/applications/structs"
)

type AppService struct {
	repo applications.AppRepo
}

func CreateNewAppService(r applications.AppRepo) *AppService {
	return &AppService{
		repo: r,
	}
}

func (a *AppService) GetAppById(ctx context.Context, appId, langId uint) (structs.App, error) {

	if appId == 0 || langId == 0 {
		return structs.App{}, globalerrors.ERR_ID_INVALID
	}

	return a.repo.GetAppById(ctx, appId, langId)
}

func (a *AppService) GetAllApps(ctx context.Context, langId uint) ([]structs.App, error) {

	if langId == 0 {
		return []structs.App{}, globalerrors.ERR_ID_INVALID
	}

	return a.repo.GetAllApps(ctx, langId)
}
