package operatingsystem

import (
	"context"

	"github.com/Mikel-217/smafo/internal/api/operating_system/structs"
)

type OsRepo interface {
	GetOsById(ctx context.Context, id uint) (structs.OperatingSystem, error)
	GetOsByName(ctx context.Context, name string) (structs.OperatingSystem, error)
	GetAllOs(ctx context.Context) ([]structs.OperatingSystem, error)
}
