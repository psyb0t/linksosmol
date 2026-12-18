package db

import (
	"context"
	"errors"
	"net/url"
	"os"
	"path/filepath"

	commondb "github.com/psyb0t/common-go/db"
	"github.com/psyb0t/common-go/db/postgresql"
	"github.com/psyb0t/common-go/db/sqlite"
	sqlitegorm "github.com/psyb0t/common-go/db/sqlite/gorm"
	"github.com/psyb0t/ctxerrors"
	"github.com/psyb0t/ctxerrors/commerr"
	"github.com/psyb0t/linksosmol/internal/pkg/db/migrations"
	"gorm.io/gorm"
	"gorm.io/gorm/logger"
)

type Driver string

const (
	SQLite   Driver = "sqlite"
	Postgres Driver = "postgres"

	privateDirectoryMode = 0o700
	sqlitePragmas        = "_pragma=busy_timeout(5000)&_pragma=journal_mode(WAL)"
)

type Database struct {
	Gorm  *gorm.DB
	Close func() error
}

func Open(ctx context.Context, driver Driver, sqlitePath string) (Database, error) {
	switch driver {
	case SQLite:
		return openSQLite(sqlitePath)
	case Postgres:
		return openPostgres(ctx)
	default:
		return Database{}, ctxerrors.Wrap(commerr.ErrInvalidArgument, "unsupported database driver")
	}
}

func openSQLite(path string) (Database, error) {
	if path == "" {
		return Database{}, ctxerrors.Wrap(commerr.ErrInvalidArgument, "empty SQLite path")
	}

	absolute, err := filepath.Abs(path)
	if err != nil {
		return Database{}, ctxerrors.Wrap(err, "resolve SQLite path")
	}

	if err := os.MkdirAll(filepath.Dir(absolute), privateDirectoryMode); err != nil {
		return Database{}, ctxerrors.Wrap(err, "create SQLite directory")
	}

	dsn := url.URL{Scheme: "file", Path: filepath.ToSlash(absolute), RawQuery: sqlitePragmas}

	orm, err := gorm.Open(sqlitegorm.Open(dsn.String()), &gorm.Config{
		Logger: commondb.NewGormSlogLogger().LogMode(logger.Silent), TranslateError: true,
	})
	if err != nil {
		return Database{}, ctxerrors.Wrap(err, "open SQLite")
	}

	pool, err := orm.DB()
	if err != nil {
		return Database{}, ctxerrors.Wrap(err, "get SQLite connection pool")
	}

	pool.SetMaxOpenConns(1)

	if err := sqlite.MigrateUp(pool, migrations.SQLite, &migrations.FS); err != nil {
		return Database{}, ctxerrors.Wrap(errors.Join(err, pool.Close()), "migrate SQLite")
	}

	return Database{Gorm: orm, Close: pool.Close}, nil
}

func openPostgres(ctx context.Context) (Database, error) {
	conn, err := postgresql.New(ctx, false)
	if err != nil {
		return Database{}, ctxerrors.Wrap(err, "open PostgreSQL")
	}

	conn.GormDB.Logger = conn.GormDB.Logger.LogMode(logger.Silent)

	if err := conn.MigrateUp(migrations.Postgres, &migrations.FS); err != nil {
		return Database{}, ctxerrors.Wrap(errors.Join(err, conn.Close()), "migrate PostgreSQL")
	}

	return Database{Gorm: conn.GormDB, Close: conn.Close}, nil
}
