package server_test

import (
	"context"
	"log"
	"os"
	"testing"

	"github.com/janobono/captcha-service/internal/config"
	tst "github.com/janobono/captcha-service/test"
)

var testDbCfg *config.DbConfig

func TestMain(m *testing.M) {
	ctx := context.Background()

	postgresContainer, err := tst.StartPostgresContainer(ctx)
	if err != nil {
		log.Fatalf("could not start container: %v", err)
	}
	testDbCfg = postgresContainer.DbConfig

	code := m.Run()

	_ = postgresContainer.Container.Terminate(ctx)
	os.Exit(code)
}
