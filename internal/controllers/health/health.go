package health

import (
	"net/http"
	"sync"

	"01-basic-api-calling/internal/controllers/health/responses"
	"01-basic-api-calling/internal/domain/interfaces"

	"github.com/gin-gonic/gin"
)

// Controller serves the health HTTP request.
type Controller struct {
	healthSvc interfaces.HealthService
}

var (
	ctrl     *Controller
	ctrlOnce sync.Once
)

// NewController returns the health controller. The same instance is reused.
func NewController(svc interfaces.HealthService) *Controller {
	ctrlOnce.Do(func() {
		ctrl = &Controller{
			healthSvc: svc,
		}
	})

	return ctrl
}

// Health writes a successful status when the server is up.
func (sc *Controller) Health(ctx *gin.Context) {
	ctx.JSON(http.StatusOK, responses.HealthResponse{Status: sc.healthSvc.Status()})
}
