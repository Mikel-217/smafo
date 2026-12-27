package structs

// Used for executing a command inside the vm
// Use this with a post
//
// URL:
// /api2/json/nodes/{nodeId}/quemu/{vmid}/agent/exec
type PromoxAgentExec struct {
	NodeName string   `json:"node"`
	VmId     int      `json:"vmid"` // TODO (MK): Check this!
	Commands []string `json:"command"`
}
