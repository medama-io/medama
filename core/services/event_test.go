package services_test

import (
	"bytes"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/medama-io/medama/api"
	"github.com/medama-io/medama/metest"
	"github.com/medama-io/medama/middlewares"
	"github.com/medama-io/medama/util"
	"github.com/stretchr/testify/require"
)

// newTestEventServer wires the ogen server the same way cmd/start.go does so
// tests exercise routing, request decoding, and middleware together.
func newTestEventServer(t *testing.T) *httptest.Server {
	t.Helper()

	_, ctx, handler, _ := metest.NewTestHandler(t)

	auth, err := util.NewAuthService(ctx, false)
	require.NoError(t, err)

	apiServer, err := api.NewServer(
		handler,
		middlewares.NewAuthHandler(auth),
		api.WithMiddleware(middlewares.RequestContext()),
	)
	require.NoError(t, err)

	mux := http.NewServeMux()
	mux.Handle("/api/", http.StripPrefix("/api", apiServer))

	server := httptest.NewServer(mux)
	t.Cleanup(server.Close)

	return server
}

// TestPostEventHitContentTypes ensures POST /api/event/hit accepts the content
// described in the contract. It prevents silent failures when OpenAPI is changed
func TestPostEventHitContentTypes(t *testing.T) {
	server := newTestEventServer(t)

	// A valid unload event: it needs no registered website, so a 204 proves the
	// request was decoded and handled.
	const body = `{"e":"unload","b":"01jtestbeaconid","m":1500}`

	tests := []struct {
		name        string
		contentType string
		wantStatus  int
	}{
		{
			name:        "application json",
			contentType: "application/json",
			wantStatus:  http.StatusNoContent,
		},
		{
			name:        "beacon text plain",
			contentType: "text/plain;charset=UTF-8",
			wantStatus:  http.StatusNoContent,
		},
		{
			name:        "unsupported content type",
			contentType: "application/xml",
			wantStatus:  http.StatusUnsupportedMediaType,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			req, err := http.NewRequestWithContext(
				t.Context(),
				http.MethodPost,
				server.URL+"/api/event/hit",
				bytes.NewBufferString(body),
			)
			require.NoError(t, err)
			req.Header.Set("Content-Type", tt.contentType)

			resp, err := server.Client().Do(req)
			require.NoError(t, err)

			defer resp.Body.Close()

			require.Equal(t, tt.wantStatus, resp.StatusCode)
		})
	}
}
