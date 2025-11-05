package router

import (
	"net/http"
	"os"
	"strings"
	"time"

	"github.com/LuccChagas/clean-scaffold/internal/pkg/token"
	"github.com/labstack/echo/v4"
	"github.com/labstack/echo/v4/middleware"
	"go.uber.org/zap"
)

// ZapLoggerMiddleware creates a middleware that logs HTTP requests using zap
func ZapLoggerMiddleware(logger *zap.Logger) echo.MiddlewareFunc {
	return func(next echo.HandlerFunc) echo.HandlerFunc {
		return func(c echo.Context) error {
			start := time.Now()

			req := c.Request()
			res := c.Response()

			// Log incoming request
			logger.Info("incoming request",
				zap.String("method", req.Method),
				zap.String("uri", req.RequestURI),
				zap.String("path", req.URL.Path),
				zap.String("remote_addr", req.RemoteAddr),
				zap.String("user_agent", req.UserAgent()),
			)

			// Process request
			err := next(c)

			// Calculate request duration
			duration := time.Since(start)

			// Log response details
			fields := []zap.Field{
				zap.String("method", req.Method),
				zap.String("path", req.URL.Path),
				zap.Int("status", res.Status),
				zap.Int64("size", res.Size),
				zap.Duration("duration", duration),
				zap.String("duration_human", duration.String()),
			}

			// Add error field if present
			if err != nil {
				fields = append(fields, zap.Error(err))
				logger.Error("request completed with error", fields...)
			} else {
				// Log at different levels based on status code
				if res.Status >= 500 {
					logger.Error("request completed", fields...)
				} else if res.Status >= 400 {
					logger.Warn("request completed", fields...)
				} else {
					logger.Info("request completed", fields...)
				}
			}

			return err
		}
	}
}

func loadMiddlewares(e *echo.Echo, logger *zap.Logger) {
	// CORS middleware
	e.Use(middleware.CORSWithConfig(middleware.CORSConfig{
		AllowOrigins: []string{"*"}, //temp
		AllowHeaders: []string{echo.HeaderOrigin, echo.HeaderContentType, echo.HeaderAccept},
		AllowMethods: middleware.DefaultCORSConfig.AllowMethods,
	}))

	// Zap logging middleware
	e.Use(ZapLoggerMiddleware(logger))

	// Recovery middleware with zap logging
	e.Use(middleware.RecoverWithConfig(middleware.RecoverConfig{
		LogErrorFunc: func(c echo.Context, err error, stack []byte) error {
			logger.Error("panic recovered",
				zap.String("method", c.Request().Method),
				zap.String("path", c.Request().URL.Path),
				zap.Error(err),
				zap.ByteString("stack", stack),
			)
			return err
		},
	}))
}

func checkAuthorization(handlerFunc echo.HandlerFunc) echo.HandlerFunc {
	return func(c echo.Context) error {

		bearerToken := c.Request().Header.Get("Authorization")
		tokenStr := strings.Replace(bearerToken, "Bearer ", "", 1)

		maker, err := token.NewPasetoMaker(os.Getenv("TOKEN_SIGNATURE"))
		if err != nil {
			return c.JSON(http.StatusBadGateway, err.Error())
		}

		tokenPayload, err := maker.VerifyToken(tokenStr)
		if err != nil {
			return c.JSON(http.StatusBadGateway, err.Error())
		}
		c.Set("token_id", tokenPayload.ID)
		c.Set("token_user_id", tokenPayload.UserID)
		c.Set("token_user_name", tokenPayload.Username)
		c.Set("token_access_key", tokenPayload.AccessKey)
		c.Set("token_tenant_id", tokenPayload.TenantID)
		c.Set("token_expiry_at", tokenPayload.ExpiredAt)

		return handlerFunc(c)
	}
}
