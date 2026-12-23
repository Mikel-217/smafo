package structs

// /api2/json/nodes/{nodeId}/quemu/{vmid}/agent/exec
// NOTE: use this for POST only!
type PromoxAgentExec struct {
	NodeName string   `json:"node"`
	VmId     int      `json:"vmid"` // TODO (MK): Check this!
	Commands []string `json:"command"`
}
