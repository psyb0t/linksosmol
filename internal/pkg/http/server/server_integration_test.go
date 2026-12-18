//go:build integration

package server

import (
	"testing"
	"time"

	"github.com/psyb0t/linksosmol/internal/pkg/db"
	"github.com/stretchr/testify/require"
	"github.com/testcontainers/testcontainers-go"
	"github.com/testcontainers/testcontainers-go/wait"
)

const (
	postgresTestImage    = "postgres:16-alpine@sha256:f4610795587492cd4fb887c2dc3de301b813278bb6f616992061141b5f15ac36"
	postgresTestPort     = "5432/tcp"
	postgresTestUser     = "postgres"
	postgresTestPassword = "EXAMPLE-DO-NOT-USE"
)

func TestPostgreSQLAPI(t *testing.T) {
	container, err := testcontainers.Run(t.Context(), postgresTestImage,
		testcontainers.WithEnv(map[string]string{"POSTGRES_PASSWORD": postgresTestPassword}),
		testcontainers.WithExposedPorts(postgresTestPort),
		testcontainers.WithWaitStrategy(
			wait.ForLog("database system is ready to accept connections").WithOccurrence(2).WithStartupTimeout(time.Minute),
		),
	)
	testcontainers.CleanupContainer(t, container)
	require.NoError(t, err)

	host, err := container.Host(t.Context())
	require.NoError(t, err)
	port, err := container.MappedPort(t.Context(), postgresTestPort)
	require.NoError(t, err)

	t.Setenv("DB_POSTGRESQL_HOSTNAME", host)
	t.Setenv("DB_POSTGRESQL_PORT", port.Port())
	t.Setenv("DB_POSTGRESQL_USERNAME", postgresTestUser)
	t.Setenv("DB_POSTGRESQL_PASSWORD", postgresTestPassword)
	t.Setenv("DB_POSTGRESQL_DATABASE", postgresTestUser)
	t.Setenv("DB_POSTGRESQL_ISSSL", "false")

	database, err := db.Open(t.Context(), db.Postgres, "")
	require.NoError(t, err)
	t.Cleanup(func() { require.NoError(t, database.Close()) })

	srv := startTestServer(t, database)
	exerciseMCP(t, srv)
	exerciseAPI(t, srv)
}
