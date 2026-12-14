package interfaces

import "github.com/gin-gonic/gin"

type (
	// HealthController handles the health HTTP request.
	HealthController interface {
		// Health writes whether the server is up.
		Health(ctx *gin.Context)
	}

	// HealthService reports whether the server is up.
	HealthService interface {
		// Status returns the current server status.
		Status() (status string)
	}
)
