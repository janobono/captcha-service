package repository

import (
	"context"
	"crypto/rand"
	"crypto/rsa"
	"crypto/x509"
	"encoding/pem"
	"fmt"
	"time"

	"github.com/golang-jwt/jwt/v5"
	"github.com/jackc/pgx/v5/pgtype"
	"github.com/janobono/captcha-service/generated/sqlc"
	"github.com/janobono/captcha-service/internal/common"
	"github.com/janobono/captcha-service/internal/db"
)

type JwkRepository interface {
	// AddJwk creates the active key for use and deactivates the previous one. Inactive
	// keys are deleted once they have been expired for longer than retention, which
	// must cover the lifetime of the tokens they signed.
	AddJwk(ctx context.Context, use string, expiration, retention time.Duration) (*Jwk, error)
	GetActiveJwk(ctx context.Context, use string) (*Jwk, error)
	GetJwk(ctx context.Context, id pgtype.UUID) (*Jwk, error)
	GetActiveJwks(ctx context.Context) ([]*Jwk, error)
}

var _ JwkRepository = (*jwkRepository)(nil)

type jwkRepository struct {
	dataSource *db.DataSource
}

func NewJwkRepository(dataSource *db.DataSource) JwkRepository {
	return &jwkRepository{dataSource}
}

func (j *jwkRepository) AddJwk(ctx context.Context, use string, expiration, retention time.Duration) (*Jwk, error) {
	jwk, err := j.dataSource.ExecTx(ctx, func(q *sqlc.Queries) (any, error) {
		privateKey, err := rsa.GenerateKey(rand.Reader, 2048)
		if err != nil {
			return nil, err
		}
		publicKey := &privateKey.PublicKey

		privatePEM := encodePrivateKey(privateKey)
		publicPEM, err := encodePublicKey(publicKey)
		if err != nil {
			return nil, err
		}

		now := time.Now()

		jwk, err := q.AddJwk(ctx, sqlc.AddJwkParams{
			ID:         common.NewUUID(),
			Kty:        "RSA",
			Use:        use,
			Alg:        "RS256",
			PublicKey:  publicPEM,
			PrivateKey: privatePEM,
			Active:     true,
			CreatedAt:  common.TimestampUTC(now),
			ExpiresAt:  common.TimestampUTC(now.Add(expiration)),
		})

		if err != nil {
			return nil, err
		}

		err = q.DeactivateJwks(ctx, sqlc.DeactivateJwksParams{ID: jwk.ID, Use: use})
		if err != nil {
			return nil, err
		}

		err = q.DeleteNotActiveJwks(ctx, sqlc.DeleteNotActiveJwksParams{
			Use:       use,
			ExpiresAt: common.TimestampUTC(now.Add(-retention)),
		})
		if err != nil {
			return nil, err
		}

		return &jwk, nil
	})

	if err != nil {
		return nil, err
	}

	createdJwk, ok := jwk.(*sqlc.Jwk)
	if !ok {
		return nil, fmt.Errorf("invalid jwk type: %T", jwk)
	}

	return toJwk(createdJwk)
}

func (j *jwkRepository) GetActiveJwk(ctx context.Context, use string) (*Jwk, error) {
	jwk, err := j.dataSource.Queries.GetActiveJwk(ctx, use)

	if err != nil {
		return nil, err
	}

	return toJwk(&jwk)
}

func (j *jwkRepository) GetJwk(ctx context.Context, id pgtype.UUID) (*Jwk, error) {
	jwk, err := j.dataSource.Queries.GetJwk(ctx, id)

	if err != nil {
		return nil, err
	}

	return toJwk(&jwk)
}

func (j *jwkRepository) GetActiveJwks(ctx context.Context) ([]*Jwk, error) {
	jwks, err := j.dataSource.Queries.GetActiveJwks(ctx)

	if err != nil {
		return nil, err
	}

	result := make([]*Jwk, len(jwks))
	for i, dbJwk := range jwks {
		jwk, err := toJwk(&dbJwk)
		if err != nil {
			return nil, err
		}
		result[i] = jwk
	}

	return result, nil
}

func encodePrivateKey(privateKey *rsa.PrivateKey) []byte {
	privateDER := x509.MarshalPKCS1PrivateKey(privateKey)
	block := &pem.Block{
		Type:  "RSA PRIVATE KEY",
		Bytes: privateDER,
	}
	return pem.EncodeToMemory(block)
}

func encodePublicKey(publicKey *rsa.PublicKey) ([]byte, error) {
	publicDER, err := x509.MarshalPKIXPublicKey(publicKey)
	if err != nil {
		return nil, err
	}
	block := &pem.Block{
		Type:  "PUBLIC KEY",
		Bytes: publicDER,
	}
	return pem.EncodeToMemory(block), nil
}

func parsePrivate(jwk *sqlc.Jwk) (*rsa.PrivateKey, error) {
	privateKey, err := jwt.ParseRSAPrivateKeyFromPEM(jwk.PrivateKey)
	if err != nil {
		return nil, fmt.Errorf("invalid private key: %w", err)
	}
	return privateKey, nil
}

func parsePublicKey(jwk *sqlc.Jwk) (*rsa.PublicKey, error) {
	publicKey, err := jwt.ParseRSAPublicKeyFromPEM(jwk.PublicKey)
	if err != nil {
		return nil, fmt.Errorf("invalid public key: %w", err)
	}
	return publicKey, nil
}

func toJwk(jwk *sqlc.Jwk) (*Jwk, error) {
	privateKey, err := parsePrivate(jwk)

	if err != nil {
		return nil, err
	}

	publicKey, err := parsePublicKey(jwk)

	if err != nil {
		return nil, err
	}

	return &Jwk{
		ID:         jwk.ID,
		Kty:        jwk.Kty,
		Use:        jwk.Use,
		Alg:        jwk.Alg,
		PublicKey:  publicKey,
		PrivateKey: privateKey,
		Active:     jwk.Active,
		CreatedAt:  jwk.CreatedAt.Time,
		ExpiresAt:  jwk.ExpiresAt.Time,
	}, nil
}
