package provider

import "context"

// TODO (MK): add more stuff to this, so we can build different Provider (Proxmox VE, etc.)

type Provider interface {
	CheckHealth(ctx context.Context) (string, error)
	ExcecuteCommand(ctx context.Context) error
	ExcecuteRequest(ctx context.Context) error
}
