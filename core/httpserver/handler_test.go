package httpserver_test

import (
	"bytes"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/medama-io/medama/httpserver"
	"github.com/medama-io/medama/metest"
	"github.com/medama-io/medama/util"
	"github.com/stretchr/testify/require"
)

func TestNewHandlerRoutesAPI(t *testing.T) {
	_, ctx, service, _ := metest.NewTestHandler(t)
	auth, err := util.NewAuthService(ctx, false)
	require.NoError(t, err)

	handler, err := httpserver.NewHandler(httpserver.Config{
		Service: service,
		Auth:    auth,
	})
	require.NoError(t, err)

	req := httptest.NewRequestWithContext(
		ctx,
		http.MethodPost,
		"/api/event/hit",
		bytes.NewBufferString(`{"e":"unload","b":"test","m":1}`),
	)
	req.Header.Set("Content-Type", "application/json")

	rec := httptest.NewRecorder()
	handler.ServeHTTP(rec, req)
	require.Equal(t, http.StatusNoContent, rec.Code, rec.Body.String())
}
