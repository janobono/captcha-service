package service_test

import (
	"context"
	"log"
	"os"
	"testing"
	"time"

	"github.com/janobono/captcha-service/internal/config"
	"github.com/janobono/captcha-service/internal/db"
	"github.com/janobono/captcha-service/internal/repository"
	tst "github.com/janobono/captcha-service/test"
)

var (
	jwkRepository repository.JwkRepository
	testDbCfg     *config.DbConfig
)

func TestMain(m *testing.M) {
	ctx := context.Background()

	postgresContainer, err := tst.StartPostgresContainer(ctx)
	if err != nil {
		log.Fatalf("could not start container: %v", err)
	}
	testDbCfg = postgresContainer.DbConfig

	dataSource := db.NewDataSource(testDbCfg)
	jwkRepository = repository.NewJwkRepository(dataSource)

	code := m.Run()

	dataSource.Close()
	_ = postgresContainer.Container.Terminate(ctx)
	os.Exit(code)
}

func ctxSvc(t *testing.T) context.Context {
	t.Helper()
	ctx, cancel := context.WithTimeout(context.Background(), 20*time.Second)
	t.Cleanup(cancel)
	return ctx
}
