package httpserver

import (
	"context"
	"errors"

	"github.com/psyb0t/aichteeteapee/serbewr"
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

	runErr := serveUntilCanceled(ctx, httpServer, router)
	if err := errors.Join(runErr, database.Close()); err != nil {
		return ctxerrors.Wrap(err, "run link service")
	}

	return nil
}

func serveUntilCanceled(
	ctx context.Context,
	httpServer *serbewr.Server,
	router *serbewr.Router,
) error {
	// Start uses its context to drain connections. Servicepack cancels ctx
	// before shutdown, so use a separate context for the drain.
	drainContext := context.WithoutCancel(ctx)
	stopped := make(chan error, 1)
	stop := context.AfterFunc(ctx, func() {
		stopped <- httpServer.Stop(drainContext)
	})

	runErr := httpServer.Start(drainContext, router)
	if !stop() {
		return ctxerrors.Wrap(errors.Join(runErr, <-stopped), "stop HTTP listener")
	}

	return ctxerrors.Wrap(runErr, "serve HTTP")
}

// Stop is called after Servicepack cancels Run, which drains the listener
// before closing the database.
func (*Service) Stop(context.Context) error { return nil }
