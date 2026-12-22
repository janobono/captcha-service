package service_test

import (
	"sync"
	"testing"
	"time"

	"github.com/golang-jwt/jwt/v5"
	"github.com/jackc/pgx/v5"
	"github.com/janobono/captcha-service/internal/common"
	"github.com/janobono/captcha-service/internal/config"
	"github.com/janobono/captcha-service/internal/security"
	"github.com/janobono/captcha-service/internal/service"
	tst "github.com/janobono/captcha-service/test"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

const captchaUse = "captcha"

func defaultJwtCfg() *config.SecurityConfig {
	return &config.SecurityConfig{
		TokenIssuer:       "captcha-tests",
		TokenExpiresIn:    time.Minute,
		TokenJwkExpiresIn: time.Hour,
	}
}

func newJwtService(cfg *config.SecurityConfig) service.JwtService {
	return service.NewJwtService(cfg, jwkRepository)
}

func TestJwtService_IssueAndParseToken(t *testing.T) {
	tst.ResetDB(t, testDbCfg)
	js, ctx := newJwtService(defaultJwtCfg()), ctxSvc(t)

	token, err := js.GetCaptchaJwtToken(ctx)
	require.NoError(t, err)

	signed, err := token.GenerateToken(jwt.MapClaims{"key": "value"})
	require.NoError(t, err)
	claims, err := token.ParseToken(ctx, signed)
	require.NoError(t, err)

	assert.Equal(t, "value", claims["key"])
	assert.Equal(t, "captcha-tests", claims["iss"])
	assert.Equal(t, captchaUse, claims[security.TypeClaim])
}

func TestJwtService_KeyIsCachedAndShared(t *testing.T) {
	tst.ResetDB(t, testDbCfg)
	js, ctx := newJwtService(defaultJwtCfg()), ctxSvc(t)

	first, err := js.GetCaptchaJwtToken(ctx)
	require.NoError(t, err)
	second, err := js.GetCaptchaJwtToken(ctx)
	require.NoError(t, err)
	assert.Same(t, first, second)

	// Another instance picks up the stored key instead of creating its own.
	other, err := newJwtService(defaultJwtCfg()).GetCaptchaJwtToken(ctx)
	require.NoError(t, err)
	assert.Equal(t, first.KeyID(), other.KeyID())
}

func TestJwtService_ConcurrentCallsCreateOneKey(t *testing.T) {
	tst.ResetDB(t, testDbCfg)
	js, ctx := newJwtService(defaultJwtCfg()), ctxSvc(t)

	const callers = 10
	kids := make([]string, callers)
	var wg sync.WaitGroup
	for i := range callers {
		wg.Go(func() {
			token, err := js.GetCaptchaJwtToken(ctx)
			if assert.NoError(t, err) {
				kids[i] = token.KeyID()
			}
		})
	}
	wg.Wait()

	for _, kid := range kids {
		assert.Equal(t, kids[0], kid)
	}
}

func TestJwtService_RotatesExpiredKey(t *testing.T) {
	tst.ResetDB(t, testDbCfg)
	cfg := defaultJwtCfg()
	cfg.TokenJwkExpiresIn = time.Second
	js, ctx := newJwtService(cfg), ctxSvc(t)

	first, err := js.GetCaptchaJwtToken(ctx)
	require.NoError(t, err)
	signed, err := first.GenerateToken(jwt.MapClaims{"key": "value"})
	require.NoError(t, err)

	// Timestamps are stored in whole seconds, so wait one more to be clearly past expiry.
	time.Sleep(time.Until(first.KeyExpiration()) + 1100*time.Millisecond)

	second, err := js.GetCaptchaJwtToken(ctx)
	require.NoError(t, err)
	assert.NotEqual(t, first.KeyID(), second.KeyID())

	// The token outlives its key, so the key must still be available to verify it.
	_, err = second.ParseToken(ctx, signed)
	require.NoError(t, err)
}

func TestJwtService_OldTokenStillValidAfterRotation(t *testing.T) {
	tst.ResetDB(t, testDbCfg)
	ctx := ctxSvc(t)

	old, err := newJwtService(defaultJwtCfg()).GetCaptchaJwtToken(ctx)
	require.NoError(t, err)
	signed, err := old.GenerateToken(jwt.MapClaims{"key": "value"})
	require.NoError(t, err)

	_, err = jwkRepository.AddJwk(ctx, captchaUse, time.Hour, time.Minute)
	require.NoError(t, err)

	// A new instance signs with the new key, so it must look the old one up by kid.
	current, err := newJwtService(defaultJwtCfg()).GetCaptchaJwtToken(ctx)
	require.NoError(t, err)
	require.NotEqual(t, old.KeyID(), current.KeyID())

	claims, err := current.ParseToken(ctx, signed)
	require.NoError(t, err)
	assert.Equal(t, "value", claims["key"])
}

func TestJwtService_RejectsKeyForAnotherUse(t *testing.T) {
	tst.ResetDB(t, testDbCfg)
	js, ctx := newJwtService(defaultJwtCfg()), ctxSvc(t)

	token, err := js.GetCaptchaJwtToken(ctx)
	require.NoError(t, err)

	other, err := jwkRepository.AddJwk(ctx, "access", time.Hour, time.Minute)
	require.NoError(t, err)
	signed, err := security.NewJwtToken(
		jwt.SigningMethodRS256, other.PrivateKey, other.PublicKey, other.ID.String(),
		"captcha-tests", captchaUse, time.Minute, other.ExpiresAt, nil,
	).GenerateToken(jwt.MapClaims{})
	require.NoError(t, err)

	_, err = token.ParseToken(ctx, signed)
	require.ErrorContains(t, err, `expected "captcha"`)
}

func TestJwtService_GetPublicKey(t *testing.T) {
	tst.ResetDB(t, testDbCfg)
	js, ctx := newJwtService(defaultJwtCfg()), ctxSvc(t)

	token, err := js.GetCaptchaJwtToken(ctx)
	require.NoError(t, err)
	stored, err := jwkRepository.GetActiveJwk(ctx, captchaUse)
	require.NoError(t, err)

	publicKey, err := js.GetPublicKey(ctx, token.KeyID())
	require.NoError(t, err)
	assert.True(t, stored.PublicKey.Equal(publicKey))

	_, err = js.GetPublicKey(ctx, "not-a-uuid")
	assert.Error(t, err)

	_, err = js.GetPublicKey(ctx, common.NewUUID().String())
	assert.ErrorIs(t, err, pgx.ErrNoRows)
}
