package chat

import (
	"01-basic-api-calling/internal/domain/interfaces"
	chatservice "01-basic-api-calling/internal/services/chat"

	"github.com/google/wire"
)

// ProviderSet is the Wire set for the chat controller and its service.
var ProviderSet = wire.NewSet(
	NewController,
	chatservice.NewService,

	wire.Bind(new(interfaces.ChatController), new(*Controller)),
	wire.Bind(new(interfaces.ChatService), new(*chatservice.Service)),
)
