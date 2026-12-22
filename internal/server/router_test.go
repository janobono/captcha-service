package server

import (
	"strings"
	"testing"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/janobono/captcha-service/internal/config"
	"github.com/janobono/captcha-service/internal/service"
	"github.com/stretchr/testify/require"
)

func TestNewRouter_RegistersExpectedRoutes(t *testing.T) {
	gin.SetMode(gin.TestMode)

	tests := []struct {
		name        string
		contextPath string
		expected    map[string]string
	}{
		{
			name:        "api context path",
			contextPath: "/api",
			expected: map[string]string{
				httpRouteKey("GET", "/api/captcha/generate"):  "wrapper",
				httpRouteKey("POST", "/api/captcha/validate"): "wrapper",
				httpRouteKey("GET", "/api/livez"):             "wrapper",
				httpRouteKey("GET", "/api/readyz"):            "wrapper",
			},
		},
		{
			name:        "root context path",
			contextPath: "/",
			expected: map[string]string{
				httpRouteKey("GET", "/captcha/generate"):  "wrapper",
				httpRouteKey("POST", "/captcha/validate"): "wrapper",
				httpRouteKey("GET", "/livez"):             "wrapper",
				httpRouteKey("GET", "/readyz"):            "wrapper",
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			router := NewRouter(stubDependencies{serverConfig: authTestServerConfig(tt.contextPath)})
			routes := routeSet(router)
			require.Equal(t, tt.expected, routeKinds(routes))
		})
	}
}

func authTestServerConfig(contextPath string) *config.ServerConfig {
	return &config.ServerConfig{
		ContextPath: contextPath,
		CorsConfig: &config.CorsConfig{
			AllowedOrigins: []string{"http://localhost:3000"},
			AllowedMethods: []string{"GET", "POST", "PATCH", "DELETE", "OPTIONS"},
			AllowedHeaders: []string{"Authorization", "Content-Type"},
			ExposedHeaders: []string{},
			MaxAge:         time.Hour,
		},
	}
}

type stubDependencies struct {
	serverConfig *config.ServerConfig
}

func (d stubDependencies) ServerConfig() *config.ServerConfig { return d.serverConfig }
func (d stubDependencies) CaptchaService() service.CaptchaService {
	return nil
}
func (d stubDependencies) JwtService() service.JwtService { return nil }

func routeSet(router *gin.Engine) map[string]string {
	routes := make(map[string]string, len(router.Routes()))
	for _, route := range router.Routes() {
		routes[httpRouteKey(route.Method, route.Path)] = route.Handler
	}
	return routes
}

func routeKinds(routes map[string]string) map[string]string {
	kinds := make(map[string]string, len(routes))
	for route, handler := range routes {
		switch {
		case strings.Contains(handler, "ServerInterfaceWrapper"):
			kinds[route] = "wrapper"
		default:
			kinds[route] = handler
		}
	}
	return kinds
}

func httpRouteKey(method, path string) string {
	return method + " " + path
}
