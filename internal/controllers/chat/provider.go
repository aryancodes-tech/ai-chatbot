package chat

import (
	"01-basic-api-calling/internal/chat/services"
	"01-basic-api-calling/internal/domain/interfaces"

	"github.com/google/wire"
)

// ProviderSet is the Wire set for the chat controller and its service.
var ProviderSet = wire.NewSet(
	NewController,
	services.NewService,

	wire.Bind(new(interfaces.ChatController), new(*Controller)),
	wire.Bind(new(interfaces.ChatService), new(*services.Service)),
)
