package api_test

import (
	"context"
	"database/sql"
	"log"
	"os"
	"testing"
	"time"

	"github.com/gofiber/fiber/v2"
	"github.com/jackc/pgx/v5/pgxpool"
	_ "github.com/jackc/pgx/v5/stdlib"
	"github.com/pressly/goose/v3"
	"github.com/prometheus/client_golang/prometheus"
	"github.com/testcontainers/testcontainers-go/modules/postgres"

	"job4j.ru/share_trip/internal/api"
	"job4j.ru/share_trip/internal/middleware"
	"job4j.ru/share_trip/internal/observability/metrics"
	"job4j.ru/share_trip/internal/repository"
)

var (
	testCtx       context.Context
	testDB        *sql.DB
	testPool      *pgxpool.Pool
	testApp       *fiber.App
	testServer    *api.Server
	testRegistry  *prometheus.Registry
	testContainer *postgres.PostgresContainer
)

func TestMain(m *testing.M) {
	testCtx = context.Background()

	var err error

	testContainer, err = postgres.Run(
		testCtx,
		"postgres:16",
		postgres.WithDatabase("testdb"),
		postgres.WithUsername("postgres"),
		postgres.WithPassword("password"),
	)
	if err != nil {
		log.Fatalf("start postgres container: %v", err)
	}

	dsn, err := testContainer.ConnectionString(
		testCtx,
		"sslmode=disable",
	)
	if err != nil {
		log.Fatalf("get connection string: %v", err)
	}

	testDB, err = sql.Open("pgx", dsn)
	if err != nil {
		log.Fatalf("open sql db: %v", err)
	}

	waitReady(testDB)

	if err = goose.SetDialect("postgres"); err != nil {
		log.Fatalf("set goose dialect: %v", err)
	}

	if err = goose.Up(testDB, "../../migration"); err != nil {
		log.Fatalf("run migrations: %v", err)
	}

	testPool, err = pgxpool.New(testCtx, dsn)
	if err != nil {
		log.Fatalf("create pgx pool: %v", err)
	}

	// Create isolated registry for tests
	testRegistry = prometheus.NewRegistry()
	met := metrics.New(testRegistry)

	// Create repo and server with metrics
	repo := repository.NewRepoPg(testPool, met)
	testServer = api.NewServer(repo, testPool, testRegistry, met, "sharetrip-api")

	testApp = fiber.New()
	testApp.Use(api.NewHTTPMetricsMiddleware(met))
	testApp.Use(testKeycloakMiddleware())
	testServer.Route(testApp.Group(""))

	code := m.Run()

	if testPool != nil {
		testPool.Close()
	}
	if testDB != nil {
		_ = testDB.Close()
	}
	if testContainer != nil {
		_ = testContainer.Terminate(testCtx)
	}

	os.Exit(code)
}

func waitReady(db *sql.DB) {
	deadline := time.Now().Add(30 * time.Second)

	for time.Now().Before(deadline) {
		ctx, cancel := context.WithTimeout(
			context.Background(),
			2*time.Second,
		)
		err := db.PingContext(ctx)
		cancel()

		if err == nil {
			return
		}

		time.Sleep(500 * time.Millisecond)
	}

	log.Fatalf("database is not ready after timeout")
}

func testKeycloakMiddleware() fiber.Handler {
	return func(c *fiber.Ctx) error {
		testClientID := c.Get("X-Test-Client-ID", "00000000-0000-0000-0000-000000000001")
		claims := &middleware.KeycloakClaims{
			Subject:           testClientID,
			PreferredUsername: "testuser",
			Email:             "test@example.com",
			AuthorizedParty:   "sharetrip-api",
			ResourceAccess: map[string]struct {
				Roles []string `json:"roles"`
			}{
				"sharetrip-api": {
					Roles: []string{"client"},
				},
			},
		}
		c.Locals(middleware.KeycloakClaimsKey, claims)
		return c.Next()
	}
}
