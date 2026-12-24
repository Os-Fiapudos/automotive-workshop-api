package apidocs

import (
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func get(t *testing.T, mux *http.ServeMux, path string) *httptest.ResponseRecorder {
	t.Helper()
	recorder := httptest.NewRecorder()
	mux.ServeHTTP(recorder, httptest.NewRequest(http.MethodGet, path, nil))
	return recorder
}

func TestRegisterServesTheRealDocument(t *testing.T) {
	mux := http.NewServeMux()
	require.NoError(t, Register(mux, filepath.Join("..", "..", "..", DefaultSpecPath)))

	docs := get(t, mux, "/docs")
	require.Equal(t, http.StatusOK, docs.Code)
	assert.Contains(t, docs.Header().Get("Content-Type"), "text/html")
	assert.Contains(t, docs.Header().Get("Content-Security-Policy"), "default-src 'none'")
	body := docs.Body.String()
	assert.Contains(t, body, "swagger-ui-dist@"+swaggerUIVersion)
	assert.Contains(t, body, `integrity="sha384-`)
	assert.NotContains(t, body, "<script>", "no inline script")

	assert.Contains(t, get(t, mux, "/docs/init.js").Body.String(), `url: "docs/openapi.yaml"`)

	spec := get(t, mux, "/docs/openapi.yaml")
	require.Equal(t, http.StatusOK, spec.Code)
	assert.True(t, strings.HasPrefix(spec.Body.String(), "openapi:"), "serves the OpenAPI document")
	assert.Equal(t, "nosniff", spec.Header().Get("X-Content-Type-Options"))
}

func TestRegisterFailsWithoutDocument(t *testing.T) {
	assert.Error(t, Register(http.NewServeMux(), filepath.Join(t.TempDir(), "missing.yaml")))
}

func TestSpecPath(t *testing.T) {
	t.Setenv("OPENAPI_SPEC_PATH", "")
	assert.Equal(t, DefaultSpecPath, SpecPath())
	t.Setenv("OPENAPI_SPEC_PATH", "/docs/openapi.yaml")
	assert.Equal(t, "/docs/openapi.yaml", SpecPath())
}

func TestVersionMatchesCompose(t *testing.T) {
	compose, err := os.ReadFile(filepath.Join("..", "..", "..", "docker-compose.yml"))
	require.NoError(t, err)
	assert.Contains(t, string(compose), "swaggerapi/swagger-ui:v"+swaggerUIVersion,
		"apidocs and the Compose swagger-ui service must pin the same version")
}
