package server

import (
	"fmt"
	"strings"

	"github.com/gin-contrib/cors"
	"github.com/gin-gonic/gin"
	"github.com/janobono/captcha-service/generated/openapi"
)

func NewRouter(dependencies Dependencies) *gin.Engine {
	router := gin.New()

	// CORS
	router.Use(cors.New(cors.Config{
		AllowOrigins:     dependencies.ServerConfig().CorsConfig.AllowedOrigins,
		AllowMethods:     dependencies.ServerConfig().CorsConfig.AllowedMethods,
		AllowHeaders:     dependencies.ServerConfig().CorsConfig.AllowedHeaders,
		ExposeHeaders:    dependencies.ServerConfig().CorsConfig.ExposedHeaders,
		AllowCredentials: dependencies.ServerConfig().CorsConfig.AllowCredentials,
		MaxAge:           dependencies.ServerConfig().CorsConfig.MaxAge,
	}))

	serverInterface := openapi.ServerInterfaceWrapper{
		Handler: NewHandler(dependencies),
		ErrorHandler: func(ctx *gin.Context, err error, statusCode int) {
			message := fmt.Sprintf("%v", err)
			if statusCode >= 400 && statusCode < 500 && strings.Contains(message, "parameter ") {
				RespondWithError(ctx, statusCode, openapi.INVALIDFIELD, message)
				return
			}

			if statusCode >= 400 && statusCode < 500 {
				RespondWithError(ctx, statusCode, openapi.INVALIDBODY, message)
				return
			}

			if statusCode >= 500 {
				RespondWithError(ctx, statusCode, openapi.UNKNOWN, message)
				return
			}

			RespondWithError(ctx, statusCode, openapi.UNKNOWN, message)
		},
	}

	base := router.Group(dependencies.ServerConfig().ContextPath)

	// captcha
	base.GET("/captcha/generate", serverInterface.GenerateCaptcha)
	base.POST("/captcha/validate", serverInterface.ValidateCaptcha)

	// health
	base.GET("/livez", serverInterface.Livez)
	base.GET("/readyz", serverInterface.Readyz)

	return router
}
