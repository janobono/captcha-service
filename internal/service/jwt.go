package service

import (
	"context"
	"crypto/rsa"
	"errors"
	"fmt"
	"sync"
	"time"

	"github.com/golang-jwt/jwt/v5"
	"github.com/jackc/pgx/v5"
	"github.com/janobono/captcha-service/internal/common"
	"github.com/janobono/captcha-service/internal/config"
	"github.com/janobono/captcha-service/internal/repository"
	"github.com/janobono/captcha-service/internal/security"
)

const (
	jwkUseAccess  = "access"
	jwkUseRefresh = "refresh"
	jwkUseConfirm = "confirm"
	jwkUseCaptcha = "captcha"
)

// errKeyLookup marks a failure to read a key, as opposed to a token that names
// an unknown or unsuitable one.
var errKeyLookup = errors.New("key lookup failed")

type JwtService interface {
	GetCaptchaJwtToken(ctx context.Context) (*security.JwtToken, error)
	GetPublicKey(ctx context.Context, kid string) (*rsa.PublicKey, error)
}

var _ JwtService = (*jwtService)(nil)

type jwtService struct {
	securityConfig *config.SecurityConfig
	jwkRepository  repository.JwkRepository

	mutex        sync.Mutex
	captchaToken *security.JwtToken
}

func NewJwtService(securityConfig *config.SecurityConfig, jwkRepository repository.JwkRepository) JwtService {
	return &jwtService{
		securityConfig: securityConfig,
		jwkRepository:  jwkRepository,
	}
}

// GetCaptchaJwtToken signs captcha tokens with their own key and type, with the
// same lifetimes as access tokens.
func (js *jwtService) GetCaptchaJwtToken(ctx context.Context) (*security.JwtToken, error) {
	return js.getJwtToken(
		ctx,
		jwkUseCaptcha,
		js.securityConfig.TokenExpiresIn,
		js.securityConfig.TokenJwkExpiresIn,
		&js.captchaToken,
	)
}

func (js *jwtService) getJwtToken(
	ctx context.Context,
	use string,
	tokenExpiration, jwkExpiration time.Duration,
	cached **security.JwtToken,
) (*security.JwtToken, error) {
	js.mutex.Lock()
	defer js.mutex.Unlock()

	now := time.Now().UTC()

	if *cached != nil && now.Before((*cached).KeyExpiration()) {
		return *cached, nil
	}

	jwk, err := js.jwkRepository.GetActiveJwk(ctx, use)

	if err != nil && !errors.Is(err, pgx.ErrNoRows) {
		return nil, err
	}
	if errors.Is(err, pgx.ErrNoRows) || now.After(jwk.ExpiresAt) {
		jwk, err = js.jwkRepository.AddJwk(ctx, use, jwkExpiration, tokenExpiration)
		if err != nil {
			return nil, err
		}
	}

	token := security.NewJwtToken(
		jwt.SigningMethodRS256,
		jwk.PrivateKey,
		jwk.PublicKey,
		jwk.ID.String(),
		js.securityConfig.TokenIssuer,
		use,
		tokenExpiration,
		jwk.ExpiresAt,
		func(ctx context.Context, kid string) (*rsa.PublicKey, error) {
			return js.getPublicKeyForUse(ctx, kid, use)
		},
	)

	*cached = token
	return token, nil
}

func (js *jwtService) GetPublicKey(ctx context.Context, kid string) (*rsa.PublicKey, error) {
	id, err := common.StringToPgUUID(kid)
	if err != nil {
		return nil, err
	}

	jwk, err := js.jwkRepository.GetJwk(ctx, id)
	if err != nil {
		return nil, err
	}

	return jwk.PublicKey, nil
}

// getPublicKeyForUse resolves a key by kid and rejects keys issued for another use,
// so e.g. a refresh-key-signed token can't validate as an access token.
func (js *jwtService) getPublicKeyForUse(ctx context.Context, kid, use string) (*rsa.PublicKey, error) {
	id, err := common.StringToPgUUID(kid)
	if err != nil {
		return nil, err
	}

	jwk, err := js.jwkRepository.GetJwk(ctx, id)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, fmt.Errorf("unknown key %s: %w", kid, err)
	}
	if err != nil {
		return nil, fmt.Errorf("%w: %w", errKeyLookup, err)
	}

	if jwk.Use != use {
		return nil, fmt.Errorf("key %s has use %q, expected %q", kid, jwk.Use, use)
	}

	return jwk.PublicKey, nil
}
