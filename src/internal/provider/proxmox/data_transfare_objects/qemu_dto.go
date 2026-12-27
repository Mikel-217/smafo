package datatransfareobjects

type QemuDto struct {
	Id                int    `json:"VmId"`
	Name              string `json:"Name"`
	NodeName          string `json:"Node"`
	Pid               string `json:"Pid"`
	Template          string `json:"Template"`
	Status            string `json:"Status"`
	MaxCPU            uint   `json:"MaxCpu"`
	CurrentCPU        uint   `json:"CurrentCpu"`
	MaxMemory         uint   `json:"MaxMem"`
	CurrentMemory     uint   `json:"Mem"`
	Disk              uint   `json:"Disk"`
	CurrentDiskWrite  uint   `json:"DiskWrite"`
	CurrrentDiskRead  uint   `json:"DiskRead"`
	CurrentNetworkIn  uint   `json:"NetworkIn"`
	CurrentNetworkOut uint   `json:"NetworkOut"`
}
