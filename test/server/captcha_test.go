package server_test

import (
	"bytes"
	"encoding/json"
	"fmt"
	"net"
	"net/http"
	"path/filepath"
	"strconv"
	"syscall"
	"testing"
	"time"

	"github.com/janobono/captcha-service/generated/openapi"
	"github.com/janobono/captcha-service/generated/proto/captcha"
	"github.com/janobono/captcha-service/internal/server"
	tst "github.com/janobono/captcha-service/test"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"google.golang.org/genproto/googleapis/rpc/errdetails"
	"google.golang.org/grpc"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/credentials/insecure"
	"google.golang.org/grpc/status"
)

const testCaptcha = "1234abcd"

// TestServer runs the whole service, configured by environment variables, and
// calls it over HTTP and gRPC. CAPTCHA_TEST_CAPTCHA makes the answer known.
func TestServer(t *testing.T) {
	httpAddress, grpcAddress := freeAddress(t), freeAddress(t)
	setEnv(t, httpAddress, grpcAddress)

	stopped := make(chan struct{})
	go func() {
		defer close(stopped)
		server.Run(nil, nil)
	}()

	baseURL := "http://" + httpAddress + "/api"
	require.Eventually(t, func() bool {
		resp, err := http.Get(baseURL + "/readyz")
		if err != nil {
			return false
		}
		resp.Body.Close()
		return resp.StatusCode == http.StatusOK
	}, 10*time.Second, 50*time.Millisecond)

	conn, err := grpc.NewClient(grpcAddress, grpc.WithTransportCredentials(insecure.NewCredentials()))
	require.NoError(t, err)
	defer conn.Close()
	client := captcha.NewCaptchaServiceClient(conn)

	t.Run("health", func(t *testing.T) {
		for path, expected := range map[string]string{"/livez": "UP", "/readyz": "READY"} {
			var result openapi.HealthStatus
			getJSON(t, baseURL+path, &result)
			require.NotNil(t, result.Status)
			assert.Equal(t, expected, *result.Status)
		}
	})

	var generated openapi.Captcha
	getJSON(t, baseURL+"/captcha/generate", &generated)
	require.NotNil(t, generated.CaptchaToken)
	require.NotNil(t, generated.CaptchaImage)
	assert.NotEmpty(t, *generated.CaptchaImage)

	created, err := client.Create(t.Context(), &captcha.CreateRequest{})
	require.NoError(t, err)
	assert.NotEmpty(t, created.Image)

	// Tokens are accepted by both protocols, whichever one issued them.
	tests := []struct {
		name, token, text string
		code              openapi.ErrorCode
	}{
		{name: "right answer, token from http", token: *generated.CaptchaToken, text: testCaptcha},
		{name: "right answer, token from grpc", token: created.Token, text: testCaptcha},
		{name: "wrong answer", token: created.Token, text: "wrong", code: openapi.INVALIDCAPTCHA},
		{name: "malformed token", token: "not-a-token", text: testCaptcha, code: openapi.INVALIDCAPTCHA},
		{name: "blank text", token: created.Token, text: " ", code: openapi.INVALIDFIELD},
		{name: "blank token", token: " ", text: testCaptcha, code: openapi.INVALIDFIELD},
	}
	for _, tt := range tests {
		t.Run("http "+tt.name, func(t *testing.T) {
			body, err := json.Marshal(openapi.CaptchaValidate{Token: tt.token, Text: tt.text})
			require.NoError(t, err)
			requireHTTPResult(t, baseURL, body, tt.code)
		})
		t.Run("grpc "+tt.name, func(t *testing.T) {
			_, err := client.Validate(t.Context(), &captcha.ValidateRequest{Token: tt.token, Text: tt.text})
			if tt.code == "" {
				require.NoError(t, err)
				return
			}
			result := status.Convert(err)
			require.Equal(t, codes.InvalidArgument, result.Code())
			require.Len(t, result.Details(), 1)
			info, ok := result.Details()[0].(*errdetails.ErrorInfo)
			require.True(t, ok)
			require.Equal(t, string(tt.code), info.Reason)
		})
	}
	t.Run("http malformed body", func(t *testing.T) {
		requireHTTPResult(t, baseURL, []byte("{"), openapi.INVALIDBODY)
	})

	require.NoError(t, syscall.Kill(syscall.Getpid(), syscall.SIGTERM))
	select {
	case <-stopped:
	case <-time.After(10 * time.Second):
		t.Fatal("server did not stop")
	}
}

func setEnv(t *testing.T, httpAddress, grpcAddress string) {
	t.Helper()
	for key, value := range map[string]string{
		"PROD":         "false",
		"HTTP_ADDRESS": httpAddress,
		"GRPC_ADDRESS": grpcAddress,
		"CONTEXT_PATH": "/api",

		"CAPTCHA_CHARACTERS":   "abcdefghijklmnopqrstuvwxyz0123456789",
		"CAPTCHA_TEXT_LENGTH":  "8",
		"CAPTCHA_IMAGE_WIDTH":  "200",
		"CAPTCHA_IMAGE_HEIGHT": "70",
		"CAPTCHA_NOISE_LINES":  "8",
		"CAPTCHA_FONT":         filepath.Join(tst.RootDir(), "font", "RobotoMonoNerdFont-Regular.ttf"),
		"CAPTCHA_FONT_SIZE":    "32",
		"CAPTCHA_TEST_CAPTCHA": testCaptcha,

		"CORS_ALLOWED_ORIGINS":   "http://localhost:5173",
		"CORS_ALLOWED_METHODS":   "GET,POST",
		"CORS_ALLOWED_HEADERS":   "Origin,Content-Type,Accept,Authorization",
		"CORS_EXPOSED_HEADERS":   "Content-Length",
		"CORS_ALLOW_CREDENTIALS": "true",
		"CORS_MAX_AGE":           "12",

		"DB_URL":             testDbCfg.Url,
		"DB_USER":            testDbCfg.User,
		"DB_PASSWORD":        testDbCfg.Password,
		"DB_MAX_CONNECTIONS": strconv.Itoa(testDbCfg.MaxConnections),
		"DB_MIN_CONNECTIONS": strconv.Itoa(testDbCfg.MinConnections),
		"DB_MIGRATIONS_URL":  testDbCfg.MigrationsUrl,

		"SECURITY_TOKEN_ISSUER":         "captcha",
		"SECURITY_TOKEN_EXPIRES_IN":     "30",
		"SECURITY_TOKEN_JWK_EXPIRES_IN": "720",
	} {
		t.Setenv(key, value)
	}
}

func requireHTTPResult(t *testing.T, baseURL string, body []byte, code openapi.ErrorCode) {
	t.Helper()
	resp, err := http.Post(baseURL+"/captcha/validate", "application/json", bytes.NewReader(body))
	require.NoError(t, err)
	defer resp.Body.Close()
	if code == "" {
		require.Equal(t, http.StatusOK, resp.StatusCode)
		return
	}
	require.Equal(t, http.StatusBadRequest, resp.StatusCode)

	var result openapi.ErrorMessage
	require.NoError(t, json.NewDecoder(resp.Body).Decode(&result))
	require.NotNil(t, result.Code)
	require.Equal(t, code, *result.Code)
}

func getJSON(t *testing.T, url string, result any) {
	t.Helper()
	resp, err := http.Get(url)
	require.NoError(t, err)
	defer resp.Body.Close()
	require.Equal(t, http.StatusOK, resp.StatusCode)
	require.NoError(t, json.NewDecoder(resp.Body).Decode(result))
}

func freeAddress(t *testing.T) string {
	t.Helper()
	l, err := net.Listen("tcp", "127.0.0.1:0")
	require.NoError(t, err)
	defer l.Close()
	return fmt.Sprintf("127.0.0.1:%d", l.Addr().(*net.TCPAddr).Port)
}
