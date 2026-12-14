package interfaces

import (
	"context"

	"github.com/gin-gonic/gin"
)

type (
	ChatController interface {
		Chat(ctx *gin.Context)
	}

	ChatService interface {
		GenerateReply(ctx context.Context, text string) (reply string, err error)
	}
)
