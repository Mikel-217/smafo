package structs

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
	CurrrentDiskRead  uint   `json:"diskread"`
	CurrentNetworkIn  uint   `json:"netin"`
	CurrentNetworkOut uint   `json:"netout"`
}
