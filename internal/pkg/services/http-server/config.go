package httpserver

import (
	"net"
	"os"
	"strconv"
	"strings"

	"github.com/psyb0t/ctxerrors"
	"github.com/psyb0t/ctxerrors/commerr"
	"github.com/psyb0t/gonfiguration"
	"github.com/psyb0t/linksosmol/internal/pkg/db"
)

const (
	minKeyLength = 24
	maxKeyLength = 256
)

type config struct {
	Address    string `default:"127.0.0.1:8080"      env:"LINKSOSMOL_LISTEN_ADDRESS"`
	Driver     string `default:"sqlite"              env:"LINKSOSMOL_DB_DRIVER"`
	SQLitePath string `default:"data/linksosmol.db"  env:"LINKSOSMOL_SQLITE_PATH"`
	APIKey     string `env:"LINKSOSMOL_API_KEY"`
	APIKeyFile string `env:"LINKSOSMOL_API_KEY_FILE"`
}

func loadConfig() (config, error) {
	var cfg config
	if err := gonfiguration.Parse(&cfg); err != nil {
		return config{}, ctxerrors.Wrap(err, "load linksosmol configuration")
	}

	if err := cfg.validate(); err != nil {
		return config{}, ctxerrors.Wrap(err, "validate linksosmol configuration")
	}

	if cfg.APIKeyFile != "" {
		data, err := os.ReadFile(cfg.APIKeyFile)
		if err != nil {
			return config{}, ctxerrors.Wrap(err, "read API key file")
		}

		cfg.APIKey = strings.TrimSpace(string(data))
	}

	if len(cfg.APIKey) < minKeyLength || len(cfg.APIKey) > maxKeyLength ||
		strings.ContainsAny(cfg.APIKey, " \t\n\r,") {
		return config{}, ctxerrors.Wrap(
			commerr.ErrInvalidArgument,
			"API key must contain 24 to 256 characters without spaces or commas",
		)
	}

	return cfg, nil
}

func (cfg config) validate() error {
	_, port, err := net.SplitHostPort(cfg.Address)
	if err != nil {
		return ctxerrors.Wrap(err, "parse listen address")
	}

	if value, err := strconv.ParseUint(port, 10, 16); err != nil || value == 0 {
		return ctxerrors.Wrap(commerr.ErrInvalidArgument, "invalid listen port")
	}

	if db.Driver(cfg.Driver) != db.SQLite && db.Driver(cfg.Driver) != db.Postgres {
		return ctxerrors.Wrap(commerr.ErrInvalidArgument, "driver must be sqlite or postgres")
	}

	if cfg.APIKey != "" && cfg.APIKeyFile != "" {
		return ctxerrors.Wrap(commerr.ErrInvalidArgument, "configure one API key source")
	}

	return nil
}
