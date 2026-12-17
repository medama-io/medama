package services_test

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/medama-io/medama/api"
	"github.com/medama-io/medama/metest"
	"github.com/medama-io/medama/middlewares"
	"github.com/stretchr/testify/require"
)

func TestJSONRequestContentTypes(t *testing.T) {
	_, ctx, handler, _ := metest.NewTestHandler(t)
	server, err := api.NewServer(handler, nil, api.WithMiddleware(middlewares.RequestContext()))
	require.NoError(t, err)

	for _, tc := range []struct {
		path   string
		body   string
		status int
	}{
		{"/auth/login", `{"username":"missing","password":"invalid"}`, http.StatusUnauthorized},
		{"/event/hit", `{"e":"unload","b":"test-beacon","m":123}`, http.StatusNoContent},
	} {
		for _, contentType := range []string{"application/json", "text/plain;charset=UTF-8"} {
			req := httptest.NewRequestWithContext(
				ctx,
				http.MethodPost,
				tc.path,
				strings.NewReader(tc.body),
			)
			req.Header.Set("Content-Type", contentType)

			rec := httptest.NewRecorder()
			server.ServeHTTP(rec, req)
			require.Equal(t, tc.status, rec.Code, "%s (%s): %s", tc.path, contentType, rec.Body)
		}
	}
}
