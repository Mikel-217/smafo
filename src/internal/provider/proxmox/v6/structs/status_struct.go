package structs

// To get the current status of a vm.
// Use this with a get
//
// URL:
// /api2/json/nodes/{NodeId}/qemu/{VmId}/status/current
type CurrentStatus struct {
	VmId   uint   `json:"vmid"`
	Status string `json:"status"`
	// TODO (MK): Add more stuff here!
	// https://pve.proxmox.com/pve-docs-6/api-viewer/index.html#/nodes/{node}/qemu/{vmid}/status/current
}

// To shutdown a vm.
// Use this with a post
//
// URL:
// /api2/json/nodes/{NodeId}/qemu/{VmId}/status/shutdown
type ShutdownStatus struct {
	Node       string `json:"node"`
	VmId       uint   `json:"vmid"`
	ForceStop  bool   `json:"forceStop,omitempty"`
	KeepActive bool   `json:"keepActive,omitempty"`
	SkipLock   bool   `json:"skiplock,omitempty"`
	TimeOut    uint   `json:"timeout,omitempty"`
}

// To reboot a vm.
// Use this with a post
//
// URL:
// /api2/json/nodes/{NodeId}/qemu/{VmId}/status/reboot
type RebootStatus struct {
	Node    string `json:"node"`
	VmId    uint   `json:"vmid"`
	TimeOut uint   `json:"timeout,omitempty"`
}

// To start a vm.
// Use this with a post
//
// URL:
// /api2/json/nodes/{NodeId}/qemu/{VmId}/status/start
type StartStatus struct {
	Node string `json:"node"`
	VmId uint   `json:"vmid"`
	// TODO (MK): add more stuff for cluster migration:
	// https://pve.proxmox.com/pve-docs-6/api-viewer/index.html#/nodes/{node}/qemu/{vmid}/status/start
}

// To force-stop a vm.
// Use this with a post
//
// URL:
// /api2/json/nodes/{NodeId}/qemu/{VmId}/status/stop
type StopStatus struct {
	Node    string `json:"node"`
	VmId    uint   `json:"vmid"`
	TimeOut uint   `json:"timeout,omitempty"`
}

// To suspend a vm.
// Use this with a post
//
// URL:
// /api2/json/nodes/{NodeId}/qemu/{VmId}/status/suspend
type SuspendStatus struct {
	Node string `json:"node"`
	VmId uint   `json:"vmid"`
}
