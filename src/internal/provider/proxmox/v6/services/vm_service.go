package services

import (
	"context"
	"encoding/json"
	"errors"
	"strconv"

	globalerrors "github.com/Mikel-217/smafo/global/errors"
	datatransfareobjects "github.com/Mikel-217/smafo/internal/provider/proxmox/data_transfare_objects"
	"github.com/Mikel-217/smafo/internal/provider/proxmox/v6/structs"
)

// This func starts a vm
func (p *ProxmoxV6Service) StartVM(ctx context.Context, node string, vmId uint) error {

	if node != "" {
		return globalerrors.ERR_STRING_EMPTY
	}

	if vmId <= 0 {
		return globalerrors.ERR_ID_INVALID
	}

	json, err := json.Marshal(structs.StartStatus{Node: node, VmId: vmId})

	if err != nil {
		return err
	}

	if _, err := p.client.ExecuteRequest[string](ctx,
		replaceNodeIdVmId(VM_STATUS_START, node, strconv.Itoa(int(vmId))), "POST", string(json)); err != nil {
		return err
	}

	return nil
}

// This func reboots a vm
func (p *ProxmoxV6Service) RestartVM(ctx context.Context, node string, vmId uint) error {
	if node != "" {
		return globalerrors.ERR_STRING_EMPTY
	}

	if vmId <= 0 {
		return globalerrors.ERR_ID_INVALID
	}

	json, err := json.Marshal(structs.StartStatus{Node: node, VmId: vmId})

	if err != nil {
		return err
	}

	if _, err := p.client.ExecuteRequest[string](ctx,
		replaceNodeIdVmId(VM_STATUS_REBOOT, node, strconv.Itoa(int(vmId))), "POST", string(json)); err != nil {
		return err
	}

	return nil
}

// This func force stops a vm
//
// TODO (MK): add timeout here!
func (p *ProxmoxV6Service) StopVM(ctx context.Context, node string, vmId uint) error {
	if node != "" {
		return globalerrors.ERR_STRING_EMPTY
	}

	if vmId <= 0 {
		return globalerrors.ERR_ID_INVALID
	}

	json, err := json.Marshal(structs.StartStatus{Node: node, VmId: vmId})

	if err != nil {
		return err
	}

	if _, err := p.client.ExecuteRequest[string](ctx,
		replaceNodeIdVmId(VM_STATUS_STOP, node, strconv.Itoa(int(vmId))), "POST", string(json)); err != nil {
		return err
	}

	return nil
}

// This func shutdowns a vm
//
// TODO (MK): add timeout here!
func (p *ProxmoxV6Service) ShutDownVM(ctx context.Context, node string, vmId uint) error {
	if node != "" {
		return globalerrors.ERR_STRING_EMPTY
	}

	if vmId <= 0 {
		return globalerrors.ERR_ID_INVALID
	}

	json, err := json.Marshal(structs.StartStatus{Node: node, VmId: vmId})

	if err != nil {
		return err
	}

	if _, err := p.client.ExecuteRequest[string](ctx,
		replaceNodeIdVmId(VM_STATUS_SHUTDOWN, node, strconv.Itoa(int(vmId))), "POST", string(json)); err != nil {
		return err
	}

	return nil
}

// Gets the current status of a vm
func (p *ProxmoxV6Service) GetCurrentVMStatus(ctx context.Context, node string, vmId uint) (datatransfareobjects.QemuStatusDto, error) {
	return datatransfareobjects.QemuStatusDto{}, errors.ErrUnsupported
}

// Gets all vms a node has
func (p *ProxmoxV6Service) GetAllVMs(ctx context.Context, node string) ([]datatransfareobjects.QemuDto, error) {

	if node != "" {
		return []datatransfareobjects.QemuDto{}, globalerrors.ERR_STRING_EMPTY
	}

	response, err := p.client.ExecuteRequest[structs.ProxmoxQemu](ctx, replaceNodeId(NODE_GET_ALL_VM, node), "GET", "")

	if err != nil {
		return []datatransfareobjects.QemuDto{}, err
	}

	dto := make([]datatransfareobjects.QemuDto, len(response))

	for i := range response {
		dto = append(dto, response[i].TransfareToDto(node))
	}

	return dto, err
}
