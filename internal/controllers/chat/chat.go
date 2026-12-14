package chat

import (
	"net/http"
	"sync"

	constants "01-basic-api-calling/contants"
	"01-basic-api-calling/internal/controllers/chat/requests"
	"01-basic-api-calling/internal/controllers/chat/responses"
	"01-basic-api-calling/internal/domain/interfaces"

	"github.com/gin-gonic/gin"
)

// Controller serves chat HTTP requests.
type Controller struct {
	chatSvc interfaces.ChatService
}

var (
	ctrl     *Controller
	ctrlOnce sync.Once
)

// NewController returns the chat controller. The same instance is reused.
func NewController(svc interfaces.ChatService) *Controller {
	ctrlOnce.Do(func() {
		ctrl = &Controller{
			chatSvc: svc,
		}
	})

	return ctrl
}

// Chat reads the frontend text payload and returns the model reply.
func (sc *Controller) Chat(ctx *gin.Context) {
	var request requests.ChatRequest
	if err := ctx.ShouldBindJSON(&request); err != nil {
		ctx.JSON(http.StatusBadRequest, responses.ErrorResponse{
			Status: http.StatusBadRequest,
			Error:  constants.InvalidPayloadMessage,
		})
		return
	}

	if len(request.Text) == 0 {
		ctx.JSON(http.StatusBadRequest, responses.ErrorResponse{
			Status: http.StatusBadRequest,
			Error:  constants.TextRequiredMessage,
		})
		return
	}

	reply, err := sc.chatSvc.GenerateReply(ctx.Request.Context(), request.Text)
	if err != nil {
		ctx.JSON(http.StatusBadGateway, responses.ErrorResponse{
			Status: http.StatusBadGateway,
			Error:  err.Error(),
		})
		return
	}

	ctx.JSON(http.StatusOK, responses.ChatResponse{Text: reply})
}
