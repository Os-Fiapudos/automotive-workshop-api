package middleware

import (
	"context"
	"net/http"
	"strings"

	"automotive-workshop-api/internal/shared/httpx"
	"automotive-workshop-api/internal/shared/token"
)

// TokenVerifier is satisfied by *token.Manager.
type TokenVerifier interface {
	Verify(tokenString string) (token.Claims, error)
}

type userIDKey struct{}

type roleKey struct{}

// UserID returns the authenticated subject injected by RequireAuth: a
// users.id for an admin token, a customers.id for a customer token.
func UserID(ctx context.Context) (string, bool) {
	id, ok := ctx.Value(userIDKey{}).(string)
	return id, ok
}

// RoleFrom returns the authenticated token's role injected by RequireAuth.
func RoleFrom(ctx context.Context) (token.Role, bool) {
	role, ok := ctx.Value(roleKey{}).(token.Role)
	return role, ok
}

// RequireAuth rejects requests without a valid Bearer token (401) and injects
// the token's subject and role into the request context (FR3). Never logs the
// token (BR5).
func RequireAuth(tokens TokenVerifier) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			tokenString, found := strings.CutPrefix(r.Header.Get("Authorization"), "Bearer ")
			if !found || tokenString == "" {
				httpx.Error(w, http.StatusUnauthorized, "UNAUTHORIZED", "missing or invalid authorization header")
				return
			}
			claims, err := tokens.Verify(tokenString)
			if err != nil {
				httpx.Error(w, http.StatusUnauthorized, "UNAUTHORIZED", "invalid or expired token")
				return
			}
			ctx := context.WithValue(r.Context(), userIDKey{}, claims.Subject)
			ctx = context.WithValue(ctx, roleKey{}, claims.Role)
			next.ServeHTTP(w, r.WithContext(ctx))
		})
	}
}

// RequireRole rejects (403 FORBIDDEN) a request whose authenticated role is
// not role (specs/cpf-authentication/ BR9-BR11, ADR-001). It must run after
// RequireAuth; a request that reaches it without a role is treated as
// unauthenticated (401). The 403 uses the same httpx envelope as RequireAuth's
// 401 — see CLAUDE.md §17's open httpx × apierror decision.
func RequireRole(role token.Role) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			current, ok := RoleFrom(r.Context())
			if !ok {
				httpx.Error(w, http.StatusUnauthorized, "UNAUTHORIZED", "missing authentication")
				return
			}
			if current != role {
				httpx.Error(w, http.StatusForbidden, "FORBIDDEN", "this token is not allowed to access this resource")
				return
			}
			next.ServeHTTP(w, r)
		})
	}
}

// RequireAuthWithRole is RequireAuth followed by RequireRole(role): the
// single wrapper cmd/api hands to every feature (requireAdmin) and to the
// customer routes (requireCustomer).
func RequireAuthWithRole(tokens TokenVerifier, role token.Role) func(http.Handler) http.Handler {
	authenticate := RequireAuth(tokens)
	authorize := RequireRole(role)
	return func(next http.Handler) http.Handler {
		return authenticate(authorize(next))
	}
}
