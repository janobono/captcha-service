package tst

import (
	"context"
	"errors"
	"fmt"
	"os/exec"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/golang-migrate/migrate/v4"
	"github.com/janobono/captcha-service/internal/config"
	tc "github.com/testcontainers/testcontainers-go"
	"github.com/testcontainers/testcontainers-go/wait"
)

var (
	rootDir string
	once    sync.Once
)

func RootDir() string {
	once.Do(func() {
		out, err := exec.Command("go", "list", "-m", "-f", "{{.Dir}}").Output()
		if err != nil {
			panic("cannot determine module root: " + err.Error())
		}
		rootDir = strings.TrimSpace(string(out))
	})

	return rootDir
}

type PostgresContainer struct {
	Container tc.Container
	DbConfig  *config.DbConfig
}

func StartPostgresContainer(ctx context.Context) (*PostgresContainer, error) {
	req := tc.ContainerRequest{
		Image:        "public.ecr.aws/docker/library/postgres:alpine",
		ExposedPorts: []string{"5432/tcp"},
		Env: map[string]string{
			"POSTGRES_PASSWORD": "app",
			"POSTGRES_USER":     "app",
			"POSTGRES_DB":       "app",
		},
		WaitingFor: wait.ForAll(
			wait.ForListeningPort("5432/tcp"),
			// The postgres image logs this line twice: once for the temporary server used
			// during initdb, and again once the real server is up after the restart.
			wait.ForLog("database system is ready to accept connections").WithOccurrence(2),
		).WithDeadline(45 * time.Second),
	}

	postgres, err := tc.GenericContainer(ctx, tc.GenericContainerRequest{
		ContainerRequest: req,
		Started:          true,
	})
	if err != nil {
		return nil, err
	}

	host, err := postgres.Host(ctx)
	if err != nil {
		return nil, err
	}
	p, err := postgres.MappedPort(ctx, "5432")
	if err != nil {
		return nil, err
	}

	rootDir = RootDir()

	return &PostgresContainer{
		Container: postgres,
		DbConfig: &config.DbConfig{
			Url:            fmt.Sprintf("%s:%s/app", host, p.Port()),
			User:           "app",
			Password:       "app",
			MaxConnections: 5,
			MinConnections: 2,
			MigrationsUrl:  fmt.Sprintf("file://%s/migrations", rootDir),
		},
	}, nil
}

func ResetDB(t *testing.T, dbConfig *config.DbConfig) {
	t.Helper()

	if dbConfig == nil {
		t.Fatalf("testDbCfg is nil, TestMain probably did not initialize it")
	}

	dsn := fmt.Sprintf(
		"postgres://%s:%s@%s?sslmode=disable",
		dbConfig.User,
		dbConfig.Password,
		dbConfig.Url,
	)

	m, err := migrate.New(dbConfig.MigrationsUrl, dsn)
	if err != nil {
		t.Fatalf("failed to init migrator: %v", err)
	}
	defer m.Close()

	version, dirty, err := m.Version()
	if err != nil {
		// this just means: no migrations have been applied yet
		if errors.Is(err, migrate.ErrNilVersion) {
			t.Log("DB migration state: no migration yet (treating as version=0 dirty=false)")
		} else {
			t.Fatalf("version error: %v", err)
		}
	} else {
		t.Logf("DB migration state: version=%d dirty=%v", version, dirty)

		// only try to go down if we actually have some version
		if err := m.Down(); err != nil && !errors.Is(err, migrate.ErrNoChange) {
			t.Fatalf("failed to migrate down: %v", err)
		}

		version, dirty, err = m.Version()
		if err != nil && !errors.Is(err, migrate.ErrNilVersion) {
			t.Fatalf("version error after down: %v", err)
		}
		t.Logf("DB migration state after all down: version=%v dirty=%v", version, dirty)
	}

	// Now always migrate up to latest
	if err := m.Up(); err != nil && !errors.Is(err, migrate.ErrNoChange) {
		t.Fatalf("failed to migrate up: %v", err)
	}

	version, dirty, err = m.Version()
	if err != nil {
		t.Fatalf("version error after up: %v", err)
	}
	t.Logf("DB migration state after all up: version=%d dirty=%v", version, dirty)
}
