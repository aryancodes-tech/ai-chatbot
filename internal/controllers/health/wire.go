//go:build wireinject
// +build wireinject

package health

import "github.com/google/wire"

// Wire builds the health controller and its service.
func Wire() (*Controller, error) {
	panic(wire.Build(ProviderSet))
}
