package health

import (
	"01-basic-api-calling/internal/domain/interfaces"
	healthservice "01-basic-api-calling/internal/services/health"

	"github.com/google/wire"
)

// ProviderSet is the Wire set for the health controller and its service.
var ProviderSet = wire.NewSet(
	NewController,
	healthservice.NewService,

	wire.Bind(new(interfaces.HealthController), new(*Controller)),
	wire.Bind(new(interfaces.HealthService), new(*healthservice.Service)),
)
