//go:build wireinject
// +build wireinject

package chat

import (
	"github.com/google/wire"
	"github.com/openai/openai-go/v3"
)

// Wire builds the chat controller and its dependencies.
func Wire(client openai.Client) (*Controller, error) {
	panic(wire.Build(ProviderSet))
}
