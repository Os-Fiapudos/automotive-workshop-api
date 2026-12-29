package token

import (
	"errors"
	"testing"
	"time"

	"github.com/golang-jwt/jwt/v5"
)

func TestGenerateVerifyRoundTrip(t *testing.T) {
	m := NewManager("test-secret", time.Hour)
	for _, role := range []Role{RoleAdmin, RoleCustomer} {
		tok, err := m.Generate("user-123", role)
		if err != nil {
			t.Fatalf("Generate: %v", err)
		}
		claims, err := m.Verify(tok)
		if err != nil {
			t.Fatalf("Verify: %v", err)
		}
		if claims.Subject != "user-123" || claims.Role != role {
			t.Fatalf("claims = %+v, want user-123/%s", claims, role)
		}
	}
}

func TestVerifyRejectsExpiredToken(t *testing.T) {
	m := NewManager("test-secret", -time.Minute) // already expired at issue time
	tok, err := m.Generate("user-123", RoleAdmin)
	if err != nil {
		t.Fatalf("Generate: %v", err)
	}
	if _, err := m.Verify(tok); !errors.Is(err, ErrInvalidToken) {
		t.Fatalf("err = %v, want ErrInvalidToken", err)
	}
}

func TestVerifyRejectsWrongSecret(t *testing.T) {
	tok, err := NewManager("secret-a", time.Hour).Generate("user-123", RoleAdmin)
	if err != nil {
		t.Fatalf("Generate: %v", err)
	}
	if _, err := NewManager("secret-b", time.Hour).Verify(tok); !errors.Is(err, ErrInvalidToken) {
		t.Fatalf("err = %v, want ErrInvalidToken", err)
	}
}

func TestVerifyRejectsGarbage(t *testing.T) {
	m := NewManager("test-secret", time.Hour)
	if _, err := m.Verify("not-a-jwt"); !errors.Is(err, ErrInvalidToken) {
		t.Fatalf("err = %v, want ErrInvalidToken", err)
	}
}

func TestVerifyRejectsWrongSigningMethod(t *testing.T) {
	m := NewManager("test-secret", time.Hour)
	now := time.Now()
	claims := jwt.RegisteredClaims{
		Subject:   "user-123",
		IssuedAt:  jwt.NewNumericDate(now),
		ExpiresAt: jwt.NewNumericDate(now.Add(time.Hour)),
	}

	t.Run("none algorithm", func(t *testing.T) {
		tok, err := jwt.NewWithClaims(jwt.SigningMethodNone, claims).SignedString(jwt.UnsafeAllowNoneSignatureType)
		if err != nil {
			t.Fatalf("SignedString: %v", err)
		}
		if _, err := m.Verify(tok); !errors.Is(err, ErrInvalidToken) {
			t.Fatalf("err = %v, want ErrInvalidToken", err)
		}
	})

	t.Run("HS384 with same secret", func(t *testing.T) {
		tok, err := jwt.NewWithClaims(jwt.SigningMethodHS384, claims).SignedString(m.secret)
		if err != nil {
			t.Fatalf("SignedString: %v", err)
		}
		if _, err := m.Verify(tok); !errors.Is(err, ErrInvalidToken) {
			t.Fatalf("err = %v, want ErrInvalidToken", err)
		}
	})
}

// signRaw signs arbitrary claims with m's secret, to build tokens Generate
// refuses to produce (no role, unknown role, no expiration).
func signRaw(t *testing.T, m *Manager, claims jwt.Claims) string {
	t.Helper()
	tok, err := jwt.NewWithClaims(jwt.SigningMethodHS256, claims).SignedString(m.secret)
	if err != nil {
		t.Fatalf("SignedString: %v", err)
	}
	return tok
}

// BR7 / AC6 of specs/cpf-authentication/: a token must carry a known role.
func TestVerifyRejectsMissingOrUnknownRole(t *testing.T) {
	m := NewManager("test-secret", time.Hour)
	now := time.Now()
	registered := jwt.RegisteredClaims{
		Subject:   "user-123",
		IssuedAt:  jwt.NewNumericDate(now),
		ExpiresAt: jwt.NewNumericDate(now.Add(time.Hour)),
	}

	for name, claims := range map[string]jwt.Claims{
		"no role (pre-Fase 3 token)": registered,
		"unknown role":               jwtClaims{RegisteredClaims: registered, Role: "superuser"},
		"empty role":                 jwtClaims{RegisteredClaims: registered, Role: ""},
	} {
		t.Run(name, func(t *testing.T) {
			if _, err := m.Verify(signRaw(t, m, claims)); !errors.Is(err, ErrInvalidToken) {
				t.Fatalf("err = %v, want ErrInvalidToken", err)
			}
		})
	}
}

func TestVerifyRejectsTokenWithoutExpiration(t *testing.T) {
	m := NewManager("test-secret", time.Hour)
	tok := signRaw(t, m, jwtClaims{RegisteredClaims: jwt.RegisteredClaims{Subject: "user-123"}, Role: string(RoleAdmin)})
	if _, err := m.Verify(tok); !errors.Is(err, ErrInvalidToken) {
		t.Fatalf("err = %v, want ErrInvalidToken", err)
	}
}

func TestGenerateRejectsUnknownRole(t *testing.T) {
	if _, err := NewManager("test-secret", time.Hour).Generate("user-123", Role("root")); !errors.Is(err, ErrUnknownRole) {
		t.Fatalf("err = %v, want ErrUnknownRole", err)
	}
}

// The wire format is the contract with automotive-workshop-lambda-auth
// (specs/cpf-authentication/design.md §2): a token signed elsewhere with the
// same secret, "sub" and "role" claims must verify here.
func TestVerifyAcceptsExternallyIssuedCustomerToken(t *testing.T) {
	m := NewManager("test-secret", time.Hour)
	now := time.Now()
	tok := signRaw(t, m, jwt.MapClaims{
		"sub":  "a0000000-0000-0000-0000-000000000001",
		"role": "customer",
		"iat":  now.Unix(),
		"exp":  now.Add(time.Hour).Unix(),
	})
	claims, err := m.Verify(tok)
	if err != nil {
		t.Fatalf("Verify: %v", err)
	}
	if claims.Role != RoleCustomer || claims.Subject != "a0000000-0000-0000-0000-000000000001" {
		t.Fatalf("claims = %+v", claims)
	}
}

func TestParseRole(t *testing.T) {
	for value, want := range map[string]bool{"admin": true, "customer": true, "": false, "Admin": false} {
		if _, ok := ParseRole(value); ok != want {
			t.Errorf("ParseRole(%q) ok = %v, want %v", value, ok, want)
		}
	}
}
