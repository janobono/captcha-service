package service

import (
	"context"
	"crypto/rand"
	"crypto/rsa"
	"errors"
	"net/http"
	"testing"
	"time"

	"github.com/golang-jwt/jwt/v5"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"
	"github.com/janobono/captcha-service/generated/openapi"
	"github.com/janobono/captcha-service/internal/common"
	"github.com/janobono/captcha-service/internal/config"
	"github.com/janobono/captcha-service/internal/repository"
	"github.com/janobono/captcha-service/internal/security"
	"github.com/stretchr/testify/require"
	"golang.org/x/crypto/bcrypt"
)

const captchaText = "abcd"

// stubJwkRepository serves one active key; lookups by id return other or getErr.
type stubJwkRepository struct {
	repository.JwkRepository
	active *repository.Jwk
	other  *repository.Jwk
	getErr error
}

func (r *stubJwkRepository) GetActiveJwk(context.Context, string) (*repository.Jwk, error) {
	return r.active, nil
}

func (r *stubJwkRepository) GetJwk(context.Context, pgtype.UUID) (*repository.Jwk, error) {
	return r.other, r.getErr
}

func TestValidate_Token(t *testing.T) {
	active := newJwk(t, jwkUseCaptcha)
	rotated := newJwk(t, jwkUseCaptcha)
	access := newJwk(t, jwkUseAccess)
	dbErr := errors.New("connection refused")

	tests := []struct {
		name    string
		token   string
		other   *repository.Jwk
		getErr  error
		invalid bool
		wantErr error
	}{
		{name: "valid", token: newToken(t, active, time.Minute)},
		{name: "valid with rotated key", token: newToken(t, rotated, time.Minute), other: rotated},
		{name: "malformed", token: "not-a-token", invalid: true},
		{name: "expired", token: newToken(t, active, -time.Minute), invalid: true},
		{name: "unknown key", token: newToken(t, rotated, time.Minute), getErr: pgx.ErrNoRows, invalid: true},
		{name: "key for another use", token: newToken(t, access, time.Minute), other: access, invalid: true},
		{name: "key lookup failure", token: newToken(t, rotated, time.Minute), getErr: dbErr, wantErr: dbErr},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			jwtService := NewJwtService(
				&config.SecurityConfig{TokenIssuer: "captcha", TokenExpiresIn: time.Minute, TokenJwkExpiresIn: time.Hour},
				&stubJwkRepository{active: active, other: tt.other, getErr: tt.getErr},
			)
			captchaService := NewCaptchaService(
				&config.CaptchaConfig{}, security.NewPasswordEncoder(bcrypt.MinCost), jwtService,
			)

			err := captchaService.Validate(context.Background(), &openapi.CaptchaValidate{Token: tt.token, Text: captchaText})

			var serviceError *common.ServiceError
			switch {
			case tt.invalid:
				require.ErrorAs(t, err, &serviceError)
				require.Equal(t, http.StatusBadRequest, serviceError.Status)
				require.Equal(t, string(openapi.INVALIDCAPTCHA), serviceError.Code)
			case tt.wantErr != nil:
				require.ErrorIs(t, err, tt.wantErr)
				require.False(t, errors.As(err, &serviceError))
			default:
				require.NoError(t, err)
			}
		})
	}
}

func newJwk(t *testing.T, use string) *repository.Jwk {
	t.Helper()
	key, err := rsa.GenerateKey(rand.Reader, 2048)
	require.NoError(t, err)
	return &repository.Jwk{
		ID:         common.NewUUID(),
		Use:        use,
		PublicKey:  &key.PublicKey,
		PrivateKey: key,
		ExpiresAt:  time.Now().Add(time.Hour),
	}
}

func newToken(t *testing.T, jwk *repository.Jwk, expiration time.Duration) string {
	t.Helper()
	encoded, err := security.NewPasswordEncoder(bcrypt.MinCost).Encode(captchaText)
	require.NoError(t, err)
	token, err := security.NewJwtToken(
		jwt.SigningMethodRS256, jwk.PrivateKey, jwk.PublicKey, jwk.ID.String(),
		"captcha", jwkUseCaptcha, expiration, jwk.ExpiresAt, nil,
	).GenerateToken(jwt.MapClaims{tokenKey: encoded})
	require.NoError(t, err)
	return token
}
