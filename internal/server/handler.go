package server

import (
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/janobono/captcha-service/generated/openapi"
)

type handler struct {
	dependencies Dependencies
}

var _ openapi.ServerInterface = (*handler)(nil)

func NewHandler(dependencies Dependencies) openapi.ServerInterface {
	return &handler{dependencies}
}

// (GET /livez)
func (h *handler) Livez(ctx *gin.Context) {
	status := "UP"
	ctx.JSON(http.StatusOK, openapi.HealthStatus{Status: &status})
}

// (GET /readyz)
func (h *handler) Readyz(ctx *gin.Context) {
	status := "READY"
	ctx.JSON(http.StatusOK, openapi.HealthStatus{Status: &status})
}
