package config

import (
	"fmt"
	"log"
	"os"
	"strconv"
	"strings"
	"time"

	"github.com/joho/godotenv"
)

type ServerConfig struct {
	Prod           bool
	GRPCAddress    string
	HTTPAddress    string
	ContextPath    string
	CaptchaConfig  *CaptchaConfig
	CorsConfig     *CorsConfig
	DbConfig       *DbConfig
	SecurityConfig *SecurityConfig
}

type CaptchaConfig struct {
	Characters  string
	TextLength  int
	Width       int
	Height      int
	NoiseLines  int
	Font        string
	FontSize    int
	TestCaptcha string
}

type CorsConfig struct {
	AllowedOrigins   []string
	AllowedMethods   []string
	AllowedHeaders   []string
	AllowCredentials bool
	ExposedHeaders   []string
	MaxAge           time.Duration
}

type DbConfig struct {
	Url            string
	User           string
	Password       string
	MaxConnections int
	MinConnections int
	MigrationsUrl  string
}

type SecurityConfig struct {
	TokenIssuer       string
	TokenExpiresIn    time.Duration
	TokenJwkExpiresIn time.Duration
}

func InitConfig() *ServerConfig {
	err := godotenv.Load(".env.local")
	if err != nil {
		log.Println("No .env.local file found")
	}

	testCaptcha, _ := EnvSafe("CAPTCHA_TEST_CAPTCHA")

	return &ServerConfig{
		Prod:        EnvBool("PROD"),
		GRPCAddress: Env("GRPC_ADDRESS"),
		HTTPAddress: Env("HTTP_ADDRESS"),
		ContextPath: Env("CONTEXT_PATH"),
		CaptchaConfig: &CaptchaConfig{
			Characters:  Env("CAPTCHA_CHARACTERS"),
			TextLength:  EnvInt("CAPTCHA_TEXT_LENGTH"),
			Width:       EnvInt("CAPTCHA_IMAGE_WIDTH"),
			Height:      EnvInt("CAPTCHA_IMAGE_HEIGHT"),
			NoiseLines:  EnvInt("CAPTCHA_NOISE_LINES"),
			Font:        Env("CAPTCHA_FONT"),
			FontSize:    EnvInt("CAPTCHA_FONT_SIZE"),
			TestCaptcha: testCaptcha,
		},
		CorsConfig: &CorsConfig{
			AllowedOrigins:   EnvSlice("CORS_ALLOWED_ORIGINS"),
			AllowedMethods:   EnvSlice("CORS_ALLOWED_METHODS"),
			AllowedHeaders:   EnvSlice("CORS_ALLOWED_HEADERS"),
			ExposedHeaders:   EnvSlice("CORS_EXPOSED_HEADERS"),
			AllowCredentials: EnvBool("CORS_ALLOW_CREDENTIALS"),
			MaxAge:           time.Duration(EnvInt("CORS_MAX_AGE")) * time.Hour,
		},
		DbConfig: &DbConfig{
			Url:            Env("DB_URL"),
			User:           Env("DB_USER"),
			Password:       Env("DB_PASSWORD"),
			MaxConnections: EnvInt("DB_MAX_CONNECTIONS"),
			MinConnections: EnvInt("DB_MIN_CONNECTIONS"),
			MigrationsUrl:  Env("DB_MIGRATIONS_URL"),
		},
		SecurityConfig: &SecurityConfig{
			TokenIssuer:       Env("SECURITY_TOKEN_ISSUER"),
			TokenExpiresIn:    time.Duration(EnvInt("SECURITY_TOKEN_EXPIRES_IN")) * time.Minute,
			TokenJwkExpiresIn: time.Duration(EnvInt("SECURITY_TOKEN_JWK_EXPIRES_IN")) * time.Minute,
		},
	}
}

func EnvSafe(key string) (string, error) {
	env, ok := os.LookupEnv(key)

	if !ok || strings.TrimSpace(env) == "" {
		return "", fmt.Errorf("configuration property %s not set", key)
	}

	return env, nil
}

func Env(key string) string {
	env, err := EnvSafe(key)

	if err != nil {
		log.Fatal(err)
	}

	return env
}

func EnvInt(key string) int {
	s := Env(key)

	result, err := strconv.Atoi(s)
	if err != nil {
		log.Fatalf("configuration property %s wrong format: %v", key, err)
	}

	return result
}

func EnvBool(key string) bool {
	s := Env(key)

	result, err := strconv.ParseBool(s)
	if err != nil {
		log.Fatalf("configuration property %s wrong format: %v", key, err)
	}

	return result
}

func EnvSlice(key string) []string {
	s := Env(key)

	values := strings.Split(s, ",")
	for i, value := range values {
		values[i] = strings.TrimSpace(value)
	}

	return values
}
