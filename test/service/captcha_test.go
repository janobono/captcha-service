package service_test

import (
	"bytes"
	"encoding/base64"
	"image/png"
	"net/http"
	"path/filepath"
	"strings"
	"testing"

	"github.com/janobono/captcha-service/generated/openapi"
	"github.com/janobono/captcha-service/internal/common"
	"github.com/janobono/captcha-service/internal/config"
	"github.com/janobono/captcha-service/internal/security"
	"github.com/janobono/captcha-service/internal/service"
	tst "github.com/janobono/captcha-service/test"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"golang.org/x/crypto/bcrypt"
)

func defaultCaptchaCfg() *config.CaptchaConfig {
	return &config.CaptchaConfig{
		Characters: "abcdefghijklmnopqrstuvwxyz0123456789",
		TextLength: 8,
		Width:      200,
		Height:     70,
		Font:       filepath.Join(tst.RootDir(), "font", "RobotoMonoNerdFont-Regular.ttf"),
		FontSize:   36,
		NoiseLines: 8,
	}
}

func newCaptchaService(cfg *config.CaptchaConfig) service.CaptchaService {
	return service.NewCaptchaService(cfg, security.NewPasswordEncoder(bcrypt.MinCost), newJwtService(defaultJwtCfg()))
}

func TestCaptchaService_GenerateImage(t *testing.T) {
	tst.ResetDB(t, testDbCfg)
	cfg := defaultCaptchaCfg()

	captcha, err := newCaptchaService(cfg).Generate(ctxSvc(t))
	require.NoError(t, err)
	require.NotNil(t, captcha.CaptchaToken)
	assert.NotEmpty(t, *captcha.CaptchaToken)
	require.NotNil(t, captcha.CaptchaImage)

	encoded, ok := strings.CutPrefix(*captcha.CaptchaImage, "data:image/png;base64,")
	require.True(t, ok)
	data, err := base64.StdEncoding.DecodeString(encoded)
	require.NoError(t, err)
	image, err := png.Decode(bytes.NewReader(data))
	require.NoError(t, err)
	assert.Equal(t, cfg.Width, image.Bounds().Dx())
	assert.Equal(t, cfg.Height, image.Bounds().Dy())
}

func TestCaptchaService_GenerateAndValidate(t *testing.T) {
	tst.ResetDB(t, testDbCfg)
	ctx := ctxSvc(t)

	// One allowed character makes the random text predictable.
	cfg := defaultCaptchaCfg()
	cfg.Characters = "x"
	cfg.TextLength = 5
	captchaService := newCaptchaService(cfg)

	captcha, err := captchaService.Generate(ctx)
	require.NoError(t, err)

	require.NoError(t, captchaService.Validate(ctx, &openapi.CaptchaValidate{Text: "xxxxx", Token: *captcha.CaptchaToken}))
	// Another instance shares the key through the database.
	require.NoError(t, newCaptchaService(cfg).Validate(ctx, &openapi.CaptchaValidate{Text: "xxxxx", Token: *captcha.CaptchaToken}))

	err = captchaService.Validate(ctx, &openapi.CaptchaValidate{Text: "xxxx", Token: *captcha.CaptchaToken})
	var serviceError *common.ServiceError
	require.ErrorAs(t, err, &serviceError)
	assert.Equal(t, http.StatusBadRequest, serviceError.Status)
	assert.Equal(t, string(openapi.INVALIDCAPTCHA), serviceError.Code)
}

func TestCaptchaService_TestCaptcha(t *testing.T) {
	tst.ResetDB(t, testDbCfg)
	ctx := ctxSvc(t)
	cfg := defaultCaptchaCfg()
	cfg.TestCaptcha = "1234abcd"
	captchaService := newCaptchaService(cfg)

	captcha, err := captchaService.Generate(ctx)
	require.NoError(t, err)
	require.NoError(t, captchaService.Validate(ctx, &openapi.CaptchaValidate{Text: "1234abcd", Token: *captcha.CaptchaToken}))
}

func TestCaptchaService_MissingFont(t *testing.T) {
	cfg := defaultCaptchaCfg()
	cfg.Font = "missing.ttf"

	_, err := newCaptchaService(cfg).Generate(ctxSvc(t))
	require.ErrorContains(t, err, "missing.ttf")
}
