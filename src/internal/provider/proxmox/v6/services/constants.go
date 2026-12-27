package services

import "strings"

const (
	NODE_ID_REPLACE = "{NodeId}"
	VM_ID_REPLACE   = "{VmId}"
)

const (
	NODE_GET_ALL_VM = "/api2/json/nodes/{NodeId}/quemu"

	VM_STATUS_CURRENT  = "/api2/json/nodes/{NodeId}/qemu/{VmId}/status/current"
	VM_STATUS_START    = "/api2/json/nodes/{NodeId}/qemu/{VmId}/status/start"
	VM_STATUS_SHUTDOWN = "/api2/json/nodes/{NodeId}/qemu/{VmId}/status/sutdown"
	VM_STATUS_STOP     = "/api2/json/nodes/{NodeId}/qemu/{VmId}/status/stop"
	VM_STATUS_SUSPEND  = "/api2/json/nodes/{NodeId}/qemu/{VmId}/status/suspend"
	VM_STATUS_REBOOT   = "/api2/json/nodes/{NodeId}/qemu/{VmId}/status/reboot"
)

func replaceNodeId(url, nodeId string) string {
	return strings.ReplaceAll(url, NODE_ID_REPLACE, nodeId)
}

func replaceNodeIdVmId(url, nodeId, vmId string) string {
	replacer := strings.NewReplacer(NODE_ID_REPLACE, nodeId, VM_ID_REPLACE, vmId)
	return replacer.Replace(url)
}
