package repository_test

import (
	"context"
	"log"
	"os"
	"testing"
	"time"

	"github.com/janobono/captcha-service/internal/db"
	tst "github.com/janobono/captcha-service/test"
)

var (
	DataSource *db.DataSource
)

func TestMain(m *testing.M) {
	ctx := context.Background()

	postgresContainer, err := tst.StartPostgresContainer(ctx)
	if err != nil {
		log.Fatalf("could not start container: %v", err)
	}

	DataSource = db.NewDataSource(postgresContainer.DbConfig)
	defer DataSource.Close()

	ctxPing, cancelPing := context.WithTimeout(ctx, 10*time.Second)
	defer cancelPing()
	for i := 0; i < 50; i++ {
		if err := DataSource.Pool.Ping(ctxPing); err == nil {
			break
		}
		time.Sleep(100 * time.Millisecond)
	}

	code := m.Run()

	_ = postgresContainer.Container.Terminate(ctx)

	os.Exit(code)
}
