package repository

import (
	"crypto/rsa"
	"time"

	"github.com/jackc/pgx/v5/pgtype"
)

type Jwk struct {
	ID         pgtype.UUID
	Kty        string
	Use        string
	Alg        string
	PublicKey  *rsa.PublicKey
	PrivateKey *rsa.PrivateKey
	Active     bool
	CreatedAt  time.Time
	ExpiresAt  time.Time
}
