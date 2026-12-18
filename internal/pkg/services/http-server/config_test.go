package httpserver

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/require"
)

func TestLoadConfig(t *testing.T) {
	const key = "EXAMPLE-DO-NOT-USE-CONFIG-TEST"

	t.Setenv("LINKSOSMOL_LISTEN_ADDRESS", "127.0.0.1:8080")
	t.Setenv("LINKSOSMOL_DB_DRIVER", "")
	t.Setenv("LINKSOSMOL_SQLITE_PATH", "")
	require.NoError(t, os.Unsetenv("LINKSOSMOL_DB_DRIVER"))
	require.NoError(t, os.Unsetenv("LINKSOSMOL_SQLITE_PATH"))
	t.Setenv("LINKSOSMOL_API_KEY", "")
	t.Setenv("LINKSOSMOL_API_KEY_FILE", "")

	_, err := loadConfig()
	require.Error(t, err, "missing key")

	path := filepath.Join(t.TempDir(), "api-key")
	require.NoError(t, os.WriteFile(path, []byte(key+"\n"), 0o600))
	t.Setenv("LINKSOSMOL_API_KEY_FILE", path)

	cfg, err := loadConfig()
	require.NoError(t, err)
	require.Equal(t, "sqlite", cfg.Driver)
	require.Equal(t, "data/linksosmol.db", cfg.SQLitePath)
	require.Equal(t, key, cfg.APIKey)

	t.Setenv("LINKSOSMOL_API_KEY_FILE", path+"-missing")

	_, err = loadConfig()
	require.ErrorContains(t, err, "read API key file")

	t.Setenv("LINKSOSMOL_API_KEY_FILE", path)

	t.Setenv("LINKSOSMOL_API_KEY", key)

	_, err = loadConfig()
	require.Error(t, err, "ambiguous credentials")

	t.Setenv("LINKSOSMOL_API_KEY_FILE", "")
	t.Setenv("LINKSOSMOL_DB_DRIVER", "postgres")

	cfg, err = loadConfig()
	require.NoError(t, err)
	require.Equal(t, "postgres", cfg.Driver)

	t.Setenv("LINKSOSMOL_LISTEN_ADDRESS", "127.0.0.1:0")

	_, err = loadConfig()
	require.Error(t, err, "invalid port")

	t.Setenv("LINKSOSMOL_LISTEN_ADDRESS", "invalid-address")

	_, err = loadConfig()
	require.ErrorContains(t, err, "parse listen address")
}
