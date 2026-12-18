package server

import (
	"context"
	"crypto/sha256"
	"crypto/subtle"
	"html/template"
	"net/http"

	"github.com/psyb0t/aichteeteapee"
	"github.com/psyb0t/aichteeteapee/serbewr"
	"github.com/psyb0t/aichteeteapee/serbewr/middleware"
	"github.com/psyb0t/ctxerrors"
	"github.com/psyb0t/ctxscope"
	"github.com/psyb0t/linksosmol/internal/pkg/links"
)

const (
	serviceName   = "linksosmol"
	apiKeyHeader  = aichteeteapee.HeaderNameXAPIKey
	cacheControl  = "Cache-Control"
	noStore       = "no-store"
	linksPath     = "/links"
	linkPath      = linksPath + "/{code}"
	redirectPath  = "/{code}"
	contentPolicy = "default-src 'none'; style-src 'unsafe-inline'; base-uri 'none'; " +
		"frame-ancestors 'none'; form-action 'none'"
)

type handler struct {
	links *links.Service
	key   [sha256.Size]byte
	page  *template.Template
}

func New(ctx context.Context, address string) (*serbewr.Server, error) {
	httpServer, err := serbewr.NewWithConfigAndLogger(serbewr.Config{
		ListenAddress:     address,
		ServiceName:       serviceName,
		ReadTimeout:       aichteeteapee.DefaultHTTPServerReadTimeout,
		ReadHeaderTimeout: aichteeteapee.DefaultHTTPServerReadHeaderTimeout,
		WriteTimeout:      aichteeteapee.DefaultHTTPServerWriteTimeout,
		IdleTimeout:       aichteeteapee.DefaultHTTPServerIdleTimeout,
		MaxHeaderBytes:    aichteeteapee.DefaultHTTPServerMaxHeaderBytes,
		ShutdownTimeout:   aichteeteapee.DefaultHTTPServerShutdownTimeout,
	}, ctxscope.GetLogger(ctx))
	if err != nil {
		return nil, ctxerrors.Wrap(err, "initialize links HTTP server")
	}

	return httpServer, nil
}

func Router(service *links.Service, key string) (*serbewr.Router, error) {
	h := handler{
		links: service,
		key:   sha256.Sum256([]byte(key)),
		page:  template.Must(template.New("redirect").Parse(redirectHTML)),
	}

	mcpRoute, err := h.mcpRoute()
	if err != nil {
		return nil, ctxerrors.Wrap(err, "initialize link MCP endpoint")
	}

	return &serbewr.Router{
		GlobalMiddlewares: []middleware.Middleware{
			middleware.RequestID(),
			middleware.Recovery(),
			middleware.SecurityHeaders(
				middleware.WithReferrerPolicy("no-referrer"),
				middleware.WithContentSecurityPolicy(contentPolicy),
			),
		},
		Groups: []serbewr.GroupConfig{
			{
				Path: "/",
				Routes: []serbewr.RouteConfig{
					{Method: http.MethodGet, Path: links.HealthPath, Handler: health},
					{Method: http.MethodGet, Path: redirectPath, Handler: h.redirect},
				},
			},
			{
				Path:        links.APIPrefix,
				Middlewares: []middleware.Middleware{h.requireAPIKey},
				Routes: []serbewr.RouteConfig{
					{Method: http.MethodPost, Path: linksPath, Handler: h.create},
					{Method: http.MethodGet, Path: linksPath, Handler: h.list},
					{Method: http.MethodGet, Path: linkPath, Handler: h.get},
					{Method: http.MethodPatch, Path: linkPath, Handler: h.patch},
					{Method: http.MethodDelete, Path: linkPath, Handler: h.delete},
					mcpRoute,
				},
			},
		},
	}, nil
}

func health(w http.ResponseWriter, _ *http.Request) {
	w.WriteHeader(http.StatusNoContent)
}

func (h handler) requireAPIKey(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set(cacheControl, noStore)

		keys := r.Header.Values(apiKeyHeader)
		if len(keys) == 1 {
			provided := sha256.Sum256([]byte(keys[0]))
			if subtle.ConstantTimeCompare(provided[:], h.key[:]) == 1 {
				next.ServeHTTP(w, r)

				return
			}
		}

		aichteeteapee.WriteJSON(w, http.StatusUnauthorized, aichteeteapee.ErrorResponseUnauthorized)
	})
}
