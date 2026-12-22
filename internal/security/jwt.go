package security

import (
	"context"
	"crypto/rsa"
	"errors"
	"fmt"
	"maps"
	"time"

	"github.com/golang-jwt/jwt/v5"
)

// TypeClaim holds the token type (access, refresh, confirm, captcha). Every token
// is bound to one type so a token issued for one purpose can't be replayed for another.
const TypeClaim = "typ"

type GetPublicKey func(ctx context.Context, kid string) (*rsa.PublicKey, error)

type JwtToken struct {
	algorithm       *jwt.SigningMethodRSA
	privateKey      *rsa.PrivateKey
	publicKey       *rsa.PublicKey
	kid             string
	issuer          string
	tokenType       string
	tokenExpiration time.Duration
	keyExpiration   time.Time
	getPublicKey    GetPublicKey
}

func NewJwtToken(
	algorithm *jwt.SigningMethodRSA,
	privateKey *rsa.PrivateKey,
	publicKey *rsa.PublicKey,
	kid string,
	issuer string,
	tokenType string,
	tokenExpiration time.Duration,
	keyExpiration time.Time,
	getPublicKey GetPublicKey,
) *JwtToken {
	return &JwtToken{
		algorithm:       algorithm,
		privateKey:      privateKey,
		publicKey:       publicKey,
		kid:             kid,
		issuer:          issuer,
		tokenType:       tokenType,
		tokenExpiration: tokenExpiration,
		keyExpiration:   keyExpiration,
		getPublicKey:    getPublicKey,
	}
}

func (t *JwtToken) KeyID() string {
	return t.kid
}

func (t *JwtToken) TokenType() string {
	return t.tokenType
}

func (t *JwtToken) TokenExpiration() time.Duration {
	return t.tokenExpiration
}

func (t *JwtToken) KeyExpiration() time.Time {
	return t.keyExpiration
}

func (t *JwtToken) GenerateToken(claims jwt.MapClaims) (string, error) {
	now := time.Now().UTC()

	jwtClaims := jwt.MapClaims{}
	maps.Copy(jwtClaims, claims)

	// Reserved claims are set last so callers can't override them.
	jwtClaims["iss"] = t.issuer
	jwtClaims["iat"] = now.Unix()
	jwtClaims["exp"] = now.Add(t.tokenExpiration).Unix()
	jwtClaims[TypeClaim] = t.tokenType

	token := jwt.NewWithClaims(t.algorithm, jwtClaims)
	token.Header["kid"] = t.kid
	signedToken, err := token.SignedString(t.privateKey)
	if err != nil {
		return "", fmt.Errorf("failed to sign token: %w", err)
	}

	return signedToken, nil
}

func (t *JwtToken) ParseToken(ctx context.Context, tokenString string) (jwt.MapClaims, error) {
	keyFunc := func(token *jwt.Token) (any, error) {
		return t.getKeyFunc(ctx, token)
	}

	token, err := jwt.Parse(tokenString, keyFunc, jwt.WithValidMethods([]string{t.algorithm.Alg()}))
	if err != nil {
		return nil, fmt.Errorf("error parsing token: %w", err)
	}

	claims, ok := token.Claims.(jwt.MapClaims)
	if !ok || !token.Valid {
		return nil, errors.New("invalid token")
	}

	issuer, err := claims.GetIssuer()
	if err != nil {
		return nil, fmt.Errorf("error getting issuer: %w", err)
	}

	if issuer != t.issuer {
		return nil, errors.New("invalid issuer")
	}

	tokenType, ok := claims[TypeClaim].(string)
	if !ok || tokenType != t.tokenType {
		return nil, errors.New("invalid token type")
	}

	return claims, nil
}

func (t *JwtToken) getKeyFunc(ctx context.Context, token *jwt.Token) (*rsa.PublicKey, error) {
	kid, ok := token.Header["kid"].(string)

	if !ok {
		return nil, fmt.Errorf("missing or invalid kid in header")
	}

	if kid != t.kid {
		return t.getPublicKey(ctx, kid)
	}

	return t.publicKey, nil
}
