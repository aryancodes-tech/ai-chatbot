package health

import (
	"01-basic-api-calling/internal/domain/interfaces"
	"01-basic-api-calling/internal/health/services"

	"github.com/google/wire"
)

// ProviderSet is the Wire set for the health controller and its service.
var ProviderSet = wire.NewSet(
	NewController,
	services.NewService,

	wire.Bind(new(interfaces.HealthController), new(*Controller)),
	wire.Bind(new(interfaces.HealthService), new(*services.Service)),
)
