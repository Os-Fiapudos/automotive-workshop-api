package middleware

import (
	"errors"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"automotive-workshop-api/internal/shared/token"
)

type fakeVerifier struct {
	userID string
	role   token.Role
	err    error
}

func (f fakeVerifier) Verify(string) (token.Claims, error) {
	if f.err != nil {
		return token.Claims{}, f.err
	}
	role := f.role
	if role == "" {
		role = token.RoleAdmin
	}
	return token.Claims{Subject: f.userID, Role: role}, nil
}

func protectedEcho(t *testing.T, calledUserID *string) http.Handler {
	t.Helper()
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		id, ok := UserID(r.Context())
		if !ok {
			t.Fatal("UserID not found in context")
		}
		*calledUserID = id
	})
}

func TestRequireAuthMissingHeader(t *testing.T) {
	var called string
	h := RequireAuth(fakeVerifier{userID: "u1"})(protectedEcho(t, &called))
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, httptest.NewRequest("GET", "/x", nil))

	if rec.Code != http.StatusUnauthorized {
		t.Fatalf("status = %d, want 401", rec.Code)
	}
	if called != "" {
		t.Fatal("next handler must not run")
	}
	if !strings.Contains(rec.Body.String(), `"UNAUTHORIZED"`) {
		t.Fatalf("body %q missing standard envelope", rec.Body.String())
	}
}

func TestRequireAuthWrongScheme(t *testing.T) {
	h := RequireAuth(fakeVerifier{userID: "u1"})(http.NotFoundHandler())
	rec := httptest.NewRecorder()
	req := httptest.NewRequest("GET", "/x", nil)
	req.Header.Set("Authorization", "Basic abc123")
	h.ServeHTTP(rec, req)

	if rec.Code != http.StatusUnauthorized {
		t.Fatalf("status = %d, want 401", rec.Code)
	}
}

func TestRequireAuthInvalidToken(t *testing.T) {
	h := RequireAuth(fakeVerifier{err: errors.New("bad")})(http.NotFoundHandler())
	rec := httptest.NewRecorder()
	req := httptest.NewRequest("GET", "/x", nil)
	req.Header.Set("Authorization", "Bearer sometoken")
	h.ServeHTTP(rec, req)

	if rec.Code != http.StatusUnauthorized {
		t.Fatalf("status = %d, want 401", rec.Code)
	}
}

func TestRequireAuthValidTokenInjectsUserID(t *testing.T) {
	var called string
	h := RequireAuth(fakeVerifier{userID: "user-42"})(protectedEcho(t, &called))
	rec := httptest.NewRecorder()
	req := httptest.NewRequest("GET", "/x", nil)
	req.Header.Set("Authorization", "Bearer sometoken")
	h.ServeHTTP(rec, req)

	if rec.Code != http.StatusOK {
		t.Fatalf("status = %d, want 200", rec.Code)
	}
	if called != "user-42" {
		t.Fatalf("user id in context = %q, want user-42", called)
	}
}

func serveWithBearer(h http.Handler) *httptest.ResponseRecorder {
	rec := httptest.NewRecorder()
	req := httptest.NewRequest("GET", "/x", nil)
	req.Header.Set("Authorization", "Bearer sometoken")
	h.ServeHTTP(rec, req)
	return rec
}

func TestRequireAuthInjectsRole(t *testing.T) {
	var role token.Role
	h := RequireAuth(fakeVerifier{userID: "c-1", role: token.RoleCustomer})(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		role, _ = RoleFrom(r.Context())
	}))
	serveWithBearer(h)
	if role != token.RoleCustomer {
		t.Fatalf("role = %q, want customer", role)
	}
}

// specs/cpf-authentication/ BR9-BR11: wrong role -> 403 FORBIDDEN, right role passes.
func TestRequireAuthWithRole(t *testing.T) {
	ok := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) { w.WriteHeader(http.StatusNoContent) })

	cases := []struct {
		name     string
		verifier fakeVerifier
		required token.Role
		want     int
		code     string
	}{
		{"admin on admin route", fakeVerifier{userID: "u", role: token.RoleAdmin}, token.RoleAdmin, http.StatusNoContent, ""},
		{"customer on admin route", fakeVerifier{userID: "c", role: token.RoleCustomer}, token.RoleAdmin, http.StatusForbidden, `"FORBIDDEN"`},
		{"admin on customer route", fakeVerifier{userID: "u", role: token.RoleAdmin}, token.RoleCustomer, http.StatusForbidden, `"FORBIDDEN"`},
		{"customer on customer route", fakeVerifier{userID: "c", role: token.RoleCustomer}, token.RoleCustomer, http.StatusNoContent, ""},
		{"invalid token", fakeVerifier{err: errors.New("bad")}, token.RoleAdmin, http.StatusUnauthorized, `"UNAUTHORIZED"`},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			rec := serveWithBearer(RequireAuthWithRole(tc.verifier, tc.required)(ok))
			if rec.Code != tc.want {
				t.Fatalf("status = %d, want %d", rec.Code, tc.want)
			}
			if tc.code != "" && !strings.Contains(rec.Body.String(), tc.code) {
				t.Fatalf("body %q missing %s", rec.Body.String(), tc.code)
			}
		})
	}
}

func TestRequireRoleWithoutAuthenticationIs401(t *testing.T) {
	rec := httptest.NewRecorder()
	RequireRole(token.RoleAdmin)(http.NotFoundHandler()).ServeHTTP(rec, httptest.NewRequest("GET", "/x", nil))
	if rec.Code != http.StatusUnauthorized {
		t.Fatalf("status = %d, want 401", rec.Code)
	}
}
