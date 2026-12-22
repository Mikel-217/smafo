package provider

import "context"

type Provider interface {
	CheckHealth(ctx context.Context) (string, error)
	ExcecuteCommand(ctx context.Context) error
	ExcecuteRequest(ctx context.Context) error
}
