package router

import (
	"net/http"

	constants "01-basic-api-calling/contants"
	"01-basic-api-calling/internal/controllers/chat"
	"01-basic-api-calling/internal/controllers/health"

	"github.com/gin-gonic/gin"
	"github.com/openai/openai-go/v3"
)

// New builds the HTTP router and injects the chat controller.
func New(client openai.Client) (*gin.Engine, error) {
	chatCtrl, err := chat.Wire(client)
	if err != nil {
		return nil, err
	}

	healthCtrl, err := health.Wire()
	if err != nil {
		return nil, err
	}

	gin.SetMode(gin.ReleaseMode)

	engine := gin.Default()
	engine.Use(gin.Recovery())
	engine.Use(gin.Logger())
	engine.Use(allowFrontend())

	engine.GET(constants.HealthRoute, healthCtrl.Health)
	engine.POST(constants.ChatRoute, chatCtrl.Chat)
	serveClient(engine)

	return engine, nil
}

// serveClient registers the built React page and its assets.
func serveClient(engine *gin.Engine) {
	engine.Static(constants.ClientAssetsRoute, constants.ClientAssetsDir)
	engine.StaticFile("/", constants.ClientIndexFile)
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
