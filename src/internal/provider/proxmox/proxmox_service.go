package provider

import (
	"context"

	datatransfareobjects "github.com/Mikel-217/smafo/internal/provider/proxmox/data_transfare_objects"
)

type ProxmoxService interface {
	VmService
}

type VmService interface {
	StartVM(ctx context.Context, node string, vmId uint) error
	RestartVM(ctx context.Context, node string, vmId uint) error
	StopVM(ctx context.Context, node string, vmId uint) error
	ShutDownVM(ctx context.Context, node string, vmId uint) error
	GetCurrentVMStatus(ctx context.Context, node string, vmId uint) (datatransfareobjects.QemuStatusDto, error)
	GetAllVMs(ctx context.Context, node string) ([]datatransfareobjects.QemuDto, error)
}

// type NodeService interface {
// 	// TODO (MK): add stuff here!
// }
