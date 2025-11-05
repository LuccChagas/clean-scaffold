package router

import (
	"github.com/LuccChagas/clean-scaffold/internal/app/handler"
	"github.com/labstack/echo/v4"
	"go.uber.org/zap"
)

// Router - Add here all handler interfaces
type Router struct {
	User   handler.UserHandlerInterface
	Logger *zap.Logger
}

func NewRouter(user handler.UserHandlerInterface, logger *zap.Logger) *Router {
	return &Router{
		User:   user,
		Logger: logger,
	}
}

// Serve
// @title Swagger project API
// @version 1.0
// @description Document API
// @contact.name API Support
// @contact.url http://www.swagger.io/support
// @contact.email support@swagger.io
// @host www
// @BasePath /
// @schemes https
func (router *Router) Serve() {
	e := echo.New()

	// Disable Echo's default logger in favor of zap
	e.HideBanner = true
	e.HidePort = false

	// Load middlewares with zap logger
	loadMiddlewares(e, router.Logger)

	router.endpoints(e)

	// Log server start
	router.Logger.Info("starting server on port 8080")

	// Start server
	if err := e.Start(":8080"); err != nil {
		router.Logger.Fatal("server failed to start", zap.Error(err))
	}
}
