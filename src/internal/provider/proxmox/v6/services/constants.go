package services

import "strings"

const (
	NODE_ID_REPLACE = "{NodeId}"
	VM_ID_REPLACE   = "{VmId}"
)

const (
	STATUS_CURRENT  = "/api2/json/nodes/{NodeId}/qemu/{VmId}/status/current"
	STATUS_START    = "/api2/json/nodes/{NodeId}/qemu/{VmId}/status/start"
	STATUS_SHUTDOWN = "/api2/json/nodes/{NodeId}/qemu/{VmId}/status/sutdown"
	STATUS_STOP     = "/api2/json/nodes/{NodeId}/qemu/{VmId}/status/stop"
	STATUS_SUSPEND  = "/api2/json/nodes/{NodeId}/qemu/{VmId}/status/suspend"
	STATUS_REBOOT   = "/api2/json/nodes/{NodeId}/qemu/{VmId}/status/reboot"
)

func replaceNodeIdVmId(url, nodeId, vmId string) string {
	replacer := strings.NewReplacer(NODE_ID_REPLACE, nodeId, VM_ID_REPLACE, vmId)
	return replacer.Replace(url)
}
