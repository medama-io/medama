package httpserver

import (
	"fmt"
	"net/http"
	"net/http/pprof"

	generate "github.com/medama-io/medama"
	"github.com/medama-io/medama/api"
	"github.com/medama-io/medama/middlewares"
	"github.com/medama-io/medama/services"
	"github.com/medama-io/medama/util"
	"github.com/ogen-go/ogen/middleware"
)

type Config struct {
	Service            *services.Handler
	Auth               *util.AuthService
	Commit             string
	CORSAllowedOrigins []string
	Profiler           bool
}

func NewHandler(cfg Config) (http.Handler, error) {
	mw := []middleware.Middleware{
		middlewares.RequestLogger(),
		middlewares.RequestContext(),
		middlewares.Recovery(),
	}

	apiHandler, err := api.NewServer(
		cfg.Service,
		middlewares.NewAuthHandler(cfg.Auth),
		api.WithMiddleware(mw...),
		api.WithErrorHandler(middlewares.ErrorHandler),
		api.WithNotFound(middlewares.NotFound()),
	)
	if err != nil {
		return nil, fmt.Errorf("failed to create server: %w", err)
	}

	// We need to add additional static routes for the web app.
	mux := http.NewServeMux()
	mux.Handle("/openapi.yaml", http.FileServer(http.FS(generate.OpenAPIDocument)))
	mux.Handle("/api/", http.StripPrefix("/api", apiHandler))

	// Start CPU profiling if enabled.
	if cfg.Profiler {
		mux.HandleFunc("/debug/pprof/", pprof.Index)
		mux.HandleFunc("/debug/pprof/cmdline", pprof.Cmdline)
		mux.HandleFunc("/debug/pprof/profile", pprof.Profile)
		mux.HandleFunc("/debug/pprof/symbol", pprof.Symbol)
		mux.HandleFunc("/debug/pprof/trace", pprof.Trace)
	}

	// SPA client.
	if err := services.SetupAssetHandler(mux, cfg.Service.RuntimeConfig); err != nil {
		return nil, fmt.Errorf("failed to setup asset handler: %w", err)
	}

	// Apply custom CORS middleware to the mux handler
	handler := middlewares.CORSAllowedOriginsMiddleware(cfg.CORSAllowedOrigins)(mux)

	// Compression middleware.
	handler = middlewares.Compress()(handler)

	// X-API-Commit header for client-side cache busting.
	handler = middlewares.XAPICommitMiddleware(cfg.Commit)(handler)

	// RateLimiter middleware to limit requests with coarse IP prefixes. Ensure this is applied last to the handler chain.
	handler = middlewares.NewRateLimiter(handler)

	return handler, nil
}
