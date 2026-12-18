package httpserver

import (
	"context"
	"net"
	"net/http"
	"path/filepath"
	"testing"
	"time"

	"github.com/stretchr/testify/require"
)

func TestServiceStartsSQLite(t *testing.T) {
	listener, err := (&net.ListenConfig{}).Listen(t.Context(), "tcp", "127.0.0.1:0")
	require.NoError(t, err)

	address := listener.Addr().String()
	require.NoError(t, listener.Close())

	t.Setenv("LINKSOSMOL_LISTEN_ADDRESS", address)
	t.Setenv("LINKSOSMOL_DB_DRIVER", "sqlite")
	t.Setenv("LINKSOSMOL_SQLITE_PATH", filepath.Join(t.TempDir(), "links.db"))
	t.Setenv("LINKSOSMOL_API_KEY", "EXAMPLE-DO-NOT-USE-SERVICE-TEST")
	t.Setenv("LINKSOSMOL_API_KEY_FILE", "")

	service, err := New()
	require.NoError(t, err)
	require.Equal(t, ServiceName, service.Name())

	ctx, cancel := context.WithCancel(t.Context())
	defer cancel()

	done := make(chan error, 1)

	go func() { done <- service.Run(ctx) }()

	t.Cleanup(func() {
		cancel()

		select {
		case err := <-done:
			require.NoError(t, err)
		case <-time.After(5 * time.Second):
			t.Error("service did not stop")
		}
	})

	client := &http.Client{Timeout: time.Second}
	require.Eventually(t, func() bool {
		req, err := http.NewRequestWithContext(
			t.Context(), http.MethodGet, "http://"+address+"/healthz", nil,
		)
		if err != nil {
			return false
		}

		resp, err := client.Do(req)
		if err != nil {
			return false
		}

		closeErr := resp.Body.Close()

		return resp.StatusCode == http.StatusNoContent && closeErr == nil
	}, 5*time.Second, 20*time.Millisecond)
	require.NoError(t, service.Stop(t.Context()))
}

func TestServiceRejectsUnusableDatabase(t *testing.T) {
	t.Parallel()

	service := &Service{cfg: config{Address: "127.0.0.1:0", Driver: "sqlite"}}
	err := service.Run(t.Context())
	require.ErrorContains(t, err, "empty SQLite path")
}
