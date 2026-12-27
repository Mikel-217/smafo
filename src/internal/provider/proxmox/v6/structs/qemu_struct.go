package structs

import datatransfareobjects "github.com/Mikel-217/smafo/internal/provider/proxmox/data_transfare_objects"

// VM struct.
// Use this with a get
//
// URL:
// /api2/json/nodes/{NodeId}/quemu
type ProxmoxQemu struct {
	Id                int    `json:"vmid"`
	Name              string `json:"name"`
	Pid               string `json:"pid"`
	Template          string `json:"template"`
	Status            string `json:"status"`
	MaxCPU            uint   `json:"cpus"`
	CurrentCPU        uint   `json:"cpu"`
	MaxMemory         uint   `json:"maxmem"`
	CurrentMemory     uint   `json:"mem"`
	Disk              uint   `json:"disk"`
	CurrentDiskWrite  uint   `json:"diskwrite"`
	CurrentDiskRead   uint   `json:"diskread"`
	CurrentNetworkIn  uint   `json:"netin"`
	CurrentNetworkOut uint   `json:"netout"`
}

func (p *ProxmoxQemu) TransfareToDto(nodeName string) datatransfareobjects.QemuDto {

	if p == nil {
		return datatransfareobjects.QemuDto{}
	}

	return datatransfareobjects.QemuDto{
		Id:                p.Id,
		Name:              p.Name,
		NodeName:          nodeName,
		Pid:               p.Pid,
		Template:          p.Template,
		Status:            p.Status,
		MaxCPU:            p.MaxCPU,
		CurrentCPU:        p.CurrentCPU,
		MaxMemory:         p.MaxMemory,
		CurrentMemory:     p.CurrentMemory,
		Disk:              p.Disk,
		CurrentDiskWrite:  p.CurrentDiskWrite,
		CurrrentDiskRead:  p.CurrentDiskRead,
		CurrentNetworkIn:  p.CurrentNetworkIn,
		CurrentNetworkOut: p.CurrentNetworkOut,
	}
}
