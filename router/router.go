package router

import (
	"net/http"

	constants "01-basic-api-calling/contants"
	"01-basic-api-calling/internal/controllers/chat"

	"github.com/gin-gonic/gin"
	"github.com/openai/openai-go/v3"
)

// New builds the HTTP router and injects the chat controller.
func New(client openai.Client) (*gin.Engine, error) {
	controller, err := chat.Wire(client)
	if err != nil {
		return nil, err
	}

	gin.SetMode(gin.ReleaseMode)

	engine := gin.Default()
	engine.Use(gin.Recovery())
	engine.Use(gin.Logger())
	engine.Use(allowFrontend())

	engine.POST(constants.ChatRoute, controller.Chat)

	return engine, nil
}

// allowFrontend permits browser requests from another origin.
func allowFrontend() gin.HandlerFunc {
	return func(c *gin.Context) {
		c.Header(constants.AllowOriginHeader, constants.AllowOriginValue)
		c.Header(constants.AllowMethodsHeader, constants.AllowMethodsValue)
		c.Header(constants.AllowHeadersHeader, constants.AllowHeadersValue)

		if c.Request.Method == http.MethodOptions {
			c.AbortWithStatus(http.StatusNoContent)
			return
		}

		c.Next()
	}
}
