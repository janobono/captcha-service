package repository_test

import (
	"context"
	"crypto/rsa"
	"fmt"
	"testing"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"
	"github.com/janobono/captcha-service/internal/common"
	"github.com/janobono/captcha-service/internal/repository"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestJwkRepository_AddAndGet(t *testing.T) {
	repo, ctx := newRepo(t)
	use := uniqueUse("basic")
	ttl := 90 * time.Minute

	created, err := repo.AddJwk(ctx, use, ttl, time.Minute)
	require.NoError(t, err)

	assert.True(t, created.ID.Valid)
	assert.Equal(t, "RSA", created.Kty)
	assert.Equal(t, "RS256", created.Alg)
	assert.Equal(t, use, created.Use)
	assert.True(t, created.Active)
	assert.WithinDuration(t, time.Now(), created.CreatedAt, 5*time.Second)
	assert.InDelta(t, ttl.Seconds(), created.ExpiresAt.Sub(created.CreatedAt).Seconds(), 1)

	active, err := repo.GetActiveJwk(ctx, use)
	require.NoError(t, err)
	assertSameJwk(t, created, active)

	fetched, err := repo.GetJwk(ctx, created.ID)
	require.NoError(t, err)
	assertSameJwk(t, created, fetched)

	all, err := repo.GetActiveJwks(ctx)
	require.NoError(t, err)
	assert.Contains(t, ids(all), created.ID)
}

func TestJwkRepository_StoresMatchingKeyPair(t *testing.T) {
	repo, ctx := newRepo(t)

	created, err := repo.AddJwk(ctx, uniqueUse("pair"), time.Hour, time.Minute)
	require.NoError(t, err)

	fetched, err := repo.GetJwk(ctx, created.ID)
	require.NoError(t, err)
	require.NoError(t, fetched.PrivateKey.Validate())
	assert.True(t, fetched.PublicKey.Equal(fetched.PrivateKey.Public().(*rsa.PublicKey)))
	assert.Equal(t, 2048, fetched.PublicKey.N.BitLen())
}

func TestJwkRepository_NotFound(t *testing.T) {
	repo, ctx := newRepo(t)

	_, err := repo.GetJwk(ctx, common.NewUUID())
	assert.ErrorIs(t, err, pgx.ErrNoRows)

	_, err = repo.GetActiveJwk(ctx, uniqueUse("missing"))
	assert.ErrorIs(t, err, pgx.ErrNoRows)
}

func TestJwkRepository_Rotation_DeactivatesPrevious(t *testing.T) {
	repo, ctx := newRepo(t)
	use := uniqueUse("rotate")

	first, err := repo.AddJwk(ctx, use, time.Hour, time.Minute)
	require.NoError(t, err)
	second, err := repo.AddJwk(ctx, use, time.Hour, time.Minute)
	require.NoError(t, err)
	assert.NotEqual(t, first.ID, second.ID)

	active, err := repo.GetActiveJwk(ctx, use)
	require.NoError(t, err)
	assert.Equal(t, second.ID, active.ID)

	// The old key is kept so tokens it signed can still be verified.
	old, err := repo.GetJwk(ctx, first.ID)
	require.NoError(t, err)
	assert.False(t, old.Active)

	all, err := repo.GetActiveJwks(ctx)
	require.NoError(t, err)
	assert.Contains(t, ids(all), second.ID)
	assert.NotContains(t, ids(all), first.ID)
}

func TestJwkRepository_Rotation_DeletesExpiredInactive(t *testing.T) {
	repo, ctx := newRepo(t)
	use := uniqueUse("gc")

	// A negative expiration creates an already expired key.
	expired, err := repo.AddJwk(ctx, use, -time.Hour, time.Minute)
	require.NoError(t, err)
	current, err := repo.AddJwk(ctx, use, time.Hour, time.Minute)
	require.NoError(t, err)

	active, err := repo.GetActiveJwk(ctx, use)
	require.NoError(t, err)
	assert.Equal(t, current.ID, active.ID)

	_, err = repo.GetJwk(ctx, expired.ID)
	assert.ErrorIs(t, err, pgx.ErrNoRows)
}

func TestJwkRepository_Rotation_KeepsExpiredDuringRetention(t *testing.T) {
	repo, ctx := newRepo(t)
	use := uniqueUse("retention")

	expired, err := repo.AddJwk(ctx, use, -time.Hour, 2*time.Hour)
	require.NoError(t, err)

	_, err = repo.AddJwk(ctx, use, time.Hour, 2*time.Hour)
	require.NoError(t, err)
	kept, err := repo.GetJwk(ctx, expired.ID)
	require.NoError(t, err)
	assert.False(t, kept.Active)

	_, err = repo.AddJwk(ctx, use, time.Hour, 30*time.Minute)
	require.NoError(t, err)
	_, err = repo.GetJwk(ctx, expired.ID)
	assert.ErrorIs(t, err, pgx.ErrNoRows)
}

func TestJwkRepository_SeparateUsesAreIndependent(t *testing.T) {
	repo, ctx := newRepo(t)
	useA, useB := uniqueUse("a"), uniqueUse("b")

	// Rotating B must neither deactivate A's key nor delete it, even though it has expired.
	keyA, err := repo.AddJwk(ctx, useA, -time.Hour, time.Minute)
	require.NoError(t, err)
	_, err = repo.AddJwk(ctx, useB, time.Hour, time.Minute)
	require.NoError(t, err)
	keyB, err := repo.AddJwk(ctx, useB, time.Hour, time.Minute)
	require.NoError(t, err)

	activeA, err := repo.GetActiveJwk(ctx, useA)
	require.NoError(t, err)
	assert.Equal(t, keyA.ID, activeA.ID)

	activeB, err := repo.GetActiveJwk(ctx, useB)
	require.NoError(t, err)
	assert.Equal(t, keyB.ID, activeB.ID)
}

func newRepo(t *testing.T) (repository.JwkRepository, context.Context) {
	t.Helper()
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	t.Cleanup(cancel)
	return repository.NewJwkRepository(DataSource), ctx
}

func uniqueUse(name string) string {
	return fmt.Sprintf("%s-%d", name, time.Now().UnixNano())
}

func ids(jwks []*repository.Jwk) []pgtype.UUID {
	result := make([]pgtype.UUID, len(jwks))
	for i, jwk := range jwks {
		result[i] = jwk.ID
	}
	return result
}

func assertSameJwk(t *testing.T, expected, actual *repository.Jwk) {
	t.Helper()
	assert.Equal(t, expected.ID, actual.ID)
	assert.Equal(t, expected.Kty, actual.Kty)
	assert.Equal(t, expected.Use, actual.Use)
	assert.Equal(t, expected.Alg, actual.Alg)
	assert.Equal(t, expected.Active, actual.Active)
	assert.True(t, expected.PublicKey.Equal(actual.PublicKey))
	assert.True(t, expected.PrivateKey.Equal(actual.PrivateKey))
	assert.True(t, expected.CreatedAt.Equal(actual.CreatedAt))
	assert.True(t, expected.ExpiresAt.Equal(actual.ExpiresAt))
}
