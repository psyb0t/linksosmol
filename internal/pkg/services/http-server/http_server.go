package httpserver

import (
	"context"
	"errors"

	"github.com/psyb0t/ctxerrors"
	"github.com/psyb0t/linksosmol/internal/pkg/db"
	"github.com/psyb0t/linksosmol/internal/pkg/http/server"
	"github.com/psyb0t/linksosmol/internal/pkg/links"
)

const ServiceName = "http-server"

type Service struct {
	cfg config
}

func New() (*Service, error) {
	cfg, err := loadConfig()
	if err != nil {
		return nil, ctxerrors.Wrap(err, "configure link service")
	}

	return &Service{cfg: cfg}, nil
}

func (*Service) Name() string { return ServiceName }

func (s *Service) Run(ctx context.Context) error {
	httpServer, err := server.New(ctx, s.cfg.Address)
	if err != nil {
		return ctxerrors.Wrap(err, "create link server")
	}

	database, err := db.Open(ctx, db.Driver(s.cfg.Driver), s.cfg.SQLitePath)
	if err != nil {
		return ctxerrors.Wrap(err, "start link database")
	}

	router, err := server.Router(links.New(database.Gorm), s.cfg.APIKey)
	if err != nil {
		return ctxerrors.Wrap(errors.Join(err, database.Close()), "configure link routes")
	}

	runErr := httpServer.Start(ctx, router)
	if ctx.Err() != nil && errors.Is(runErr, context.Canceled) {
		runErr = nil
	}

	if err := errors.Join(runErr, database.Close()); err != nil {
		return ctxerrors.Wrap(err, "run link service")
	}

	return nil
}

func (*Service) Stop(context.Context) error { return nil }
