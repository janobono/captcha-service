package server

import (
	"github.com/janobono/captcha-service/internal/config"
	"github.com/janobono/captcha-service/internal/db"
	"github.com/janobono/captcha-service/internal/repository"
	"github.com/janobono/captcha-service/internal/security"
	"github.com/janobono/captcha-service/internal/service"
	"golang.org/x/crypto/bcrypt"
)

type Dependencies interface {
	ServerConfig() *config.ServerConfig
	CaptchaService() service.CaptchaService
	JwtService() service.JwtService
}

type dependencies struct {
	serverConfig   *config.ServerConfig
	captchaService service.CaptchaService
	jwtService     service.JwtService
}

var _ Dependencies = (*dependencies)(nil)

func NewDependencies(serverConfig *config.ServerConfig, dataSource *db.DataSource) Dependencies {
	jwkRepository := repository.NewJwkRepository(dataSource)

	passwordEncoder := security.NewPasswordEncoder(bcrypt.DefaultCost)

	jwtService := service.NewJwtService(serverConfig.SecurityConfig, jwkRepository)
	captchaService := service.NewCaptchaService(serverConfig.CaptchaConfig, passwordEncoder, jwtService)

	return &dependencies{
		serverConfig:   serverConfig,
		captchaService: captchaService,
		jwtService:     jwtService,
	}
}

func (d *dependencies) ServerConfig() *config.ServerConfig {
	return d.serverConfig
}

func (d *dependencies) CaptchaService() service.CaptchaService {
	return d.captchaService
}

func (d *dependencies) JwtService() service.JwtService {
	return d.jwtService
}
