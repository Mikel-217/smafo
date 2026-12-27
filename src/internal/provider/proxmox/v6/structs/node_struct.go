package structs

// Node struct.
// Use this with a get
//
// URL:
// /api2/json/nodes
type ProxmoxNode struct {
	Id             string  `json:"id"`
	Name           string  `json:"node"`
	Type           string  `json:"type"`
	Status         string  `json:"status"`
	Level          string  `json:"level,omitempty"`
	SSLFingerprint string  `json:"ssl_fingerprint"`
	UpTime         int     `json:"uptime"`
	MaxCPU         uint    `json:"maxcpu"`
	CurrentCPU     float32 `json:"cpu"`
	MaxMemory      uint    `json:"maxmem"`
	CurrentMemory  uint    `json:"mem"`
	MaxDisk        uint    `json:"maxdisk"`
	CurrentDisk    uint    `json:"disk"`
}
