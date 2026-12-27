package services

import (
	v6 "github.com/Mikel-217/smafo/internal/provider/proxmox/v6"
)

type ProxmoxV6Service struct {
	client *v6.ProxmoxClient
}

func CreateNewProxmoxV6Service(c *v6.ProxmoxClient) *ProxmoxV6Service {
	return &ProxmoxV6Service{
		client: c,
	}
}
