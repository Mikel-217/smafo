package provider

import "context"

// TODO (MK): change me!

type Provider interface {
	CheckHealth(ctx context.Context) (string, error)
	ExcecuteCommand(ctx context.Context) error
	ExcecuteRequest(ctx context.Context) error
}
