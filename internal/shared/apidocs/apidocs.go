package apidocs

import (
	"fmt"
	"net/http"
	"os"
)

// DefaultSpecPath is where the OpenAPI document lives in the repository; the
// image copies it to /docs/openapi.yaml and sets OPENAPI_SPEC_PATH.
const DefaultSpecPath = "docs/api/openapi.yaml"

// SpecPath returns OPENAPI_SPEC_PATH or DefaultSpecPath.
func SpecPath() string {
	if path := os.Getenv("OPENAPI_SPEC_PATH"); path != "" {
		return path
	}
	return DefaultSpecPath
}

// swaggerUIVersion matches the swaggerapi/swagger-ui image pinned in
// docker-compose.yml. Raising it means raising both, and recomputing the SRI
// hashes below (openssl dgst -sha384 -binary <file> | openssl base64 -A).
const swaggerUIVersion = "5.33.1"

const (
	cssURL       = "https://cdn.jsdelivr.net/npm/swagger-ui-dist@" + swaggerUIVersion + "/swagger-ui.css"
	cssIntegrity = "sha384-Ov4/wv3j2bmct8cDc5X4ngJZohVPzEmc6uDPH8WeljUxO5vtoykvMEfbu9Vh6RaW"
	jsURL        = "https://cdn.jsdelivr.net/npm/swagger-ui-dist@" + swaggerUIVersion + "/swagger-ui-bundle.js"
	jsIntegrity  = "sha384-ZPehFMQommnnuaZ4rpxgkgTT2DKFVp4hZC/7pLit+9Lek9T1YGSo23eHFbvNkXkw"
)

// The page has no inline script: the bootstrap runs from /docs/init.js so the
// Content-Security-Policy can forbid inline scripts entirely.
var page = []byte(`<!DOCTYPE html>
<html lang="en">
<head>
<meta charset="utf-8">
<meta name="viewport" content="width=device-width, initial-scale=1">
<title>Automotive Workshop API — docs</title>
<link rel="stylesheet" href="` + cssURL + `" integrity="` + cssIntegrity + `" crossorigin="anonymous">
</head>
<body>
<div id="swagger-ui"></div>
<script src="` + jsURL + `" integrity="` + jsIntegrity + `" crossorigin="anonymous"></script>
<script src="docs/init.js"></script>
</body>
</html>
`)

// The spec URL is relative to the page, so it works behind any prefix the
// gateway might add.
var initScript = []byte(`window.addEventListener("load", function () {
  window.ui = SwaggerUIBundle({ url: "docs/openapi.yaml", dom_id: "#swagger-ui", deepLinking: true });
});
`)

const contentSecurityPolicy = "default-src 'none'; " +
	"script-src 'self' https://cdn.jsdelivr.net; " +
	"style-src https://cdn.jsdelivr.net 'unsafe-inline'; " + // Swagger UI sets inline styles
	"img-src 'self' data: https://cdn.jsdelivr.net; " +
	"connect-src 'self'; " +
	"base-uri 'none'; form-action 'self'; frame-ancestors 'none'"

// Register reads the OpenAPI document at specPath once and registers the three
// public routes. It fails when the document cannot be read, so a broken image
// is noticed at startup rather than by a visitor.
func Register(mux *http.ServeMux, specPath string) error {
	spec, err := os.ReadFile(specPath) // #nosec G304 -- operator-controlled path (OPENAPI_SPEC_PATH), never request input
	if err != nil {
		return fmt.Errorf("reading the OpenAPI document: %w", err)
	}

	mux.HandleFunc("GET /docs", func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Security-Policy", contentSecurityPolicy)
		write(w, "text/html; charset=utf-8", page)
	})
	mux.HandleFunc("GET /docs/init.js", func(w http.ResponseWriter, _ *http.Request) {
		write(w, "text/javascript; charset=utf-8", initScript)
	})
	mux.HandleFunc("GET /docs/openapi.yaml", func(w http.ResponseWriter, _ *http.Request) {
		write(w, "application/yaml; charset=utf-8", spec)
	})
	return nil
}

func write(w http.ResponseWriter, contentType string, body []byte) {
	w.Header().Set("Content-Type", contentType)
	w.Header().Set("X-Content-Type-Options", "nosniff")
	w.Header().Set("Cache-Control", "no-cache")
	_, _ = w.Write(body) // the client went away; nothing to do
}
